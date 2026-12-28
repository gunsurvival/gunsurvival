import type { Self } from "../game/entities";
import { type Law, type Laws, type PullRequest, PullRequestState } from "../game/laws";
import type { People } from "../game/people";
import { el, setClass, setHidden, setText } from "./dom";
import { Ideas } from "./ideas";

const MAX_WISH = 300; // maxWish in server/internal/match/laws.go
const FEWEST_LETTERS = 3;
const RECENT_MS = 9000;
const LAW_SECONDS = 1200; // lawLasts in server/internal/game/legislation.go
const STALE_MS = 20_000;
const SIGN_MS = 1100; // as long as the ink takes in ui.css

export type LawDeskOptions = {
  selfId: number;
  people: People;
  laws: Laws;
  /** 0 if nobody on the server writes laws. */
  lawCost: number;
  onPropose(text: string): void;
};

/**
 * Where players change the rules: a button in the HUD, a dialog to write a wish, the laws in
 * force by their numbers, and how it goes with everybody's wishes. A wish costs a fortune, so
 * nothing here is sent by a single click: suggestions only fill the box, and whoever is sure
 * keeps the button down until it is signed.
 */
export class LawDesk {
  private readonly points = el("strong.points");
  /** Opens the dialog. */
  readonly button = el(
    "button.new-law",
    { type: "button" },
    el("kbd.key", {}, "L"),
    el("span", {}, "Make a wish"),
    this.points,
  );
  /** What is in force, always on screen. */
  readonly summary = el("ol.laws", { "aria-label": "Laws" });
  /** What the maintainer works on. */
  readonly progress = el("ol.pulls", { role: "log" });
  private readonly wish = el("textarea", {
    ...{ "aria-label": "Your wish", maxlength: String(MAX_WISH), rows: "4", spellcheck: "false" },
    placeholder: "What should be different from now on, for everybody?",
  });
  private readonly submit = el("button.button.sign", { type: "button" }, el("i.ink"), el("span", {}, "Hold to sign"));
  private readonly hint = el("p.hint");
  readonly dialog: HTMLElement;
  private readonly pulls = new Map<number, HTMLElement>();
  private readonly cards = new Map<number, HTMLElement>();
  private readonly chips = el("ul.ideas");
  private readonly ideas: Ideas;
  private refreshing = 0;
  private signing = 0;
  private self: Self | undefined;

  constructor(private readonly options: LawDeskOptions) {
    this.ideas = new Ideas(options.selfId, options.people, options.laws);
    this.dialog = el(
      "section.panel.law-dialog",
      { hidden: true, role: "dialog", "aria-label": "Make a wish" },
      el("h2", {}, "One wish"),
      this.wish,
      el("div.send", {}, this.hint, this.submit),
      this.chips,
    );
    this.submit.addEventListener("pointerdown", () => this.sign());
    for (const event of ["pointerup", "pointerleave", "pointercancel", "keyup", "blur"]) {
      this.submit.addEventListener(event, () => this.hesitate());
    }
    this.submit.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") e.preventDefault();
      if ((e.key === "Enter" || e.key === " ") && !e.repeat) this.sign();
    });
    this.button.addEventListener("click", () => this.toggle());
    setHidden(this.button, options.lawCost === 0);
    this.wish.addEventListener("input", () => this.explain());
    window.addEventListener("keydown", (e) => {
      if (e.ctrlKey || e.metaKey || e.altKey || !this.self) return;
      if (e.code === "Escape") this.close();
      const writing = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement;
      if (e.code !== "KeyL" || writing || options.lawCost === 0) return;
      e.preventDefault(); // or the letter lands in the box
      this.toggle();
    });
  }

  show(self: Self) {
    this.self = self;
    const { lawCost } = this.options;
    setText(this.points, `${self.points}/${lawCost}`);
    setClass(this.button, "ready", self.points >= lawCost);
    if (!this.dialog.hidden) this.explain();
  }

  /** After every change of the laws. */
  showLaws() {
    const { list } = this.options.laws;
    for (const [id, card] of this.cards) {
      if (list.some((law) => law.id === id)) continue;
      card.remove();
      this.cards.delete(id);
    }
    for (const law of list) {
      if (this.cards.has(law.id)) continue;
      const card = cardOf(law);
      this.cards.set(law.id, card);
      this.summary.append(card);
    }
    this.showStatus();
  }

  /** How the player stands in the laws. */
  showStatus() {
    const { status } = this.options.laws;
    for (const [id, card] of this.cards) {
      const line = card.querySelector<HTMLElement>(".status");
      if (line) setText(line, status.get(id) ?? "");
    }
  }

  /** How it goes with a wish. */
  follow({ id, authorId, author, text, state, comment, ideas }: PullRequest) {
    const mine = authorId === this.options.selfId;
    if (state === PullRequestState.Merged) this.ideas.learn(ideas);
    // The card of the law says the rest. Why not is only worth knowing for whoever asked.
    const enacted = state === PullRequestState.Merged || state === PullRequestState.Enacting;
    if (enacted || (state === PullRequestState.Closed && !mine)) {
      this.pulls.get(id)?.remove();
      this.pulls.delete(id);
      return;
    }
    let card = this.pulls.get(id);
    if (!card) {
      card = el("li");
      this.pulls.set(id, card);
      this.progress.append(card);
    }
    const over = state === PullRequestState.Closed || state === PullRequestState.Reverted;
    card.className = over ? "panel refused" : "panel";
    card.replaceChildren(
      el("p.wish", {}, `${author}: ${text}`),
      el(
        "p.stage",
        {},
        comment || (state === PullRequestState.Open ? "Waits for its turn" : "The Maintainer reads it twice"),
      ),
    );
    if (over) {
      const refused = card;
      this.pulls.delete(id);
      setTimeout(() => refused.remove(), RECENT_MS);
    }
  }

  /** Who killed the player: somebody to make a law about. */
  blame(player: number) {
    this.ideas.rival = player;
  }

  private suggest() {
    const { self } = this;
    this.chips.replaceChildren(
      ...this.ideas.some(self ? (self.slot ? self.gun1 : self.gun0) : 0).map((text) => {
        const chip = el("button.idea", { type: "button" }, text);
        chip.addEventListener("click", () => {
          this.wish.value = text;
          this.wish.focus();
          this.explain();
        });
        return el("li", {}, chip);
      }),
    );
  }

  private sign() {
    if (this.submit.disabled) return;
    this.submit.classList.add("signing");
    clearTimeout(this.signing);
    this.signing = window.setTimeout(() => {
      this.options.onPropose(this.wish.value.trim());
      this.wish.value = "";
      this.close();
    }, SIGN_MS);
  }

  private hesitate() {
    clearTimeout(this.signing);
    this.submit.classList.remove("signing");
  }

  private missing() {
    return Math.max(0, this.options.lawCost - (this.self?.points ?? 0));
  }

  private explain() {
    const missing = this.missing();
    setText(
      this.hint,
      missing > 0
        ? `${missing} points to go. A kill is 5, and a fifth of what they saved`
        : `It costs ${this.options.lawCost} points, and everybody has to live with it`,
    );
    const disabled = missing > 0 || this.wish.value.trim().length < FEWEST_LETTERS;
    if (this.submit.disabled !== disabled) this.submit.disabled = disabled;
  }

  private toggle() {
    if (!this.dialog.hidden) {
      this.close();
      return;
    }
    setHidden(this.dialog, false);
    this.suggest();
    // Stale ones make room for others, but never under somebody's finger.
    clearInterval(this.refreshing);
    this.refreshing = window.setInterval(() => {
      if (!this.chips.matches(":hover, :focus-within")) this.suggest();
    }, STALE_MS);
    this.explain();
    this.wish.focus();
  }

  private close() {
    clearInterval(this.refreshing);
    this.hesitate();
    setHidden(this.dialog, true);
    this.wish.blur();
  }
}

function cardOf({ id, name, text, clauses, author, secondsLeft }: Law): HTMLElement {
  const { root, title, more } = new Fold();
  root.className = "panel";
  title.append(el("b.number", {}, String(id)), name);
  more.append(
    text,
    el("ul", {}, ...clauses.map((clause) => el("li", {}, clause))),
    el("p.about", {}, `Wished for by ${author}`),
  );
  const left = el("i.time-left");
  left.style.animationDuration = `${LAW_SECONDS}s`;
  left.style.animationDelay = `${secondsLeft - LAW_SECONDS}s`;
  root.append(el("p.status"), left);
  return root;
}

/** One line that says more after a click. */
class Fold {
  readonly title = el("summary");
  readonly more = el("div.more");
  readonly root = el("li", {}, el("details", {}, this.title, this.more));

  constructor() {
    // The keyboard belongs to the game.
    this.title.addEventListener("click", () => this.title.blur());
  }
}
