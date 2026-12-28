import { pictureOf } from "../assets/looks";
import type { Self } from "../game/entities";
import { type Law, type Laws, type PullRequest, PullRequestState } from "../game/laws";
import type { People } from "../game/people";
import { el, setClass, setHidden, setText } from "./dom";
import { Ideas } from "./ideas";

const MAX_WISH = 300; // maxWish in server/internal/match/laws.go
const RECENT_MS = 9000;
const LAW_SECONDS = 300; // lawLasts in server/internal/game/legislation.go
const STALE_MS = 15_000;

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
 * force, and how it goes with everybody's wishes. Laws and wishes are one line each: who
 * wants to know more clicks it.
 */
export class LawDesk {
  private readonly points = el("strong.points");
  /** Opens the dialog. */
  readonly button = el(
    "button.new-law",
    { type: "button" },
    el("kbd.key", {}, "L"),
    el("span", {}, "New law"),
    this.points,
  );
  /** What is in force, always on screen. */
  readonly summary = el("ol.laws", { "aria-label": "Laws" });
  /** What the maintainer works on. */
  readonly progress = el("ol.pulls", { role: "log" });
  private readonly wish = el("textarea", {
    ...{ "aria-label": "Your law", maxlength: String(MAX_WISH), rows: "2", spellcheck: "false" },
    placeholder: "Or write your own. Any language, any nonsense",
  });
  private readonly submit = el("button.button", { type: "submit" }, el("span", {}, "Open PR"));
  private readonly hint = el("p.hint");
  readonly dialog: HTMLElement;
  private readonly pulls = new Map<number, Fold>();
  private readonly cards = new Map<number, HTMLElement>();
  private readonly chips = el("ul.ideas");
  private readonly ideas: Ideas;
  private refreshing = 0;
  private self: Self | undefined;

  constructor(private readonly options: LawDeskOptions) {
    this.ideas = new Ideas(options.selfId, options.people, options.laws);
    const form = el("form", {}, this.wish, el("div.send", {}, this.hint, this.submit));
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      this.propose();
    });
    this.dialog = el(
      "section.panel.law-dialog",
      { hidden: true, role: "dialog", "aria-label": "Change the rules" },
      el("h2", {}, "Change the rules"),
      this.chips,
      form,
    );
    this.button.addEventListener("click", () => this.toggle());
    setHidden(this.button, options.lawCost === 0);
    this.wish.addEventListener("keydown", (e) => {
      if (e.key === "Escape") this.close();
      if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
        e.preventDefault();
        this.propose();
      }
    });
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
  }

  /** How it goes with a wish. */
  follow({ id, authorId, author, text, state, comment, ideas }: PullRequest) {
    const mine = authorId === this.options.selfId;
    if (state === PullRequestState.Merged) this.ideas.learn(ideas);
    // The card of the law says the rest. Why not is only worth knowing for whoever asked.
    if (state === PullRequestState.Merged || (state === PullRequestState.Closed && !mine)) {
      this.pulls.get(id)?.root.remove();
      this.pulls.delete(id);
      return;
    }
    let pull = this.pulls.get(id);
    if (!pull) {
      pull = new Fold();
      this.pulls.set(id, pull);
      this.progress.append(pull.root);
    }
    const badge = badges[state] ?? "";
    pull.root.className = `panel ${badge}`;
    pull.title.replaceChildren(el("i.badge", {}, badge), text);
    pull.more.replaceChildren(`${author}: ${text}`, el("p.about", {}, comment));
    if (state === PullRequestState.Closed) pull.details.open = true;
    if (state === PullRequestState.Closed || state === PullRequestState.Reverted) {
      const { root } = pull;
      this.pulls.delete(id);
      setTimeout(() => root.remove(), RECENT_MS);
    }
  }

  /** Who killed the player: somebody to make a law about. */
  blame(player: number) {
    this.ideas.rival = player;
  }

  private suggest() {
    const { self } = this;
    this.chips.replaceChildren(
      ...this.ideas.some(self ? (self.slot ? self.gun1 : self.gun0) : 0).map(({ icon, text }) => {
        const chip = el("button.idea", { type: "button" }, el("img.icon", { src: pictureOf(icon), alt: "" }), text);
        chip.addEventListener("click", () => this.propose(text));
        return el("li", {}, chip);
      }),
    );
  }

  private propose(text = this.wish.value.trim()) {
    if (text.length < 3 || this.missing() > 0) return;
    this.options.onPropose(text);
    this.wish.value = "";
    this.close();
  }

  private missing() {
    return Math.max(0, this.options.lawCost - (this.self?.points ?? 0));
  }

  private explain() {
    const missing = this.missing();
    setText(
      this.hint,
      missing > 0
        ? `${missing} more points: 5 for a player, 1 for a creature`
        : `Costs ${this.options.lawCost} of your ${this.self?.points ?? 0} points`,
    );
    this.submit.disabled = missing > 0;
    this.chips.inert = missing > 0;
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
    setHidden(this.dialog, true);
    this.wish.blur();
  }
}

function cardOf({ icon, name, text, author, secondsLeft }: Law): HTMLElement {
  const { root, title, more } = new Fold();
  root.className = "panel";
  title.append(el("img.icon", { src: pictureOf(icon), alt: "" }), name);
  more.append(text, el("p.about", {}, `by ${author}`));
  const left = el("i.time-left");
  left.style.animationDuration = `${LAW_SECONDS}s`;
  left.style.animationDelay = `${secondsLeft - LAW_SECONDS}s`;
  root.append(left);
  return root;
}

/** One line that says more after a click. */
class Fold {
  readonly title = el("summary");
  readonly more = el("div.more");
  readonly details = el("details", {}, this.title, this.more);
  readonly root = el("li", {}, this.details);

  constructor() {
    // The keyboard belongs to the game.
    this.title.addEventListener("click", () => this.title.blur());
  }
}

const badges: Record<number, string> = {
  [PullRequestState.Open]: "open",
  [PullRequestState.Reviewing]: "review",
  [PullRequestState.Closed]: "closed",
  [PullRequestState.Reverted]: "crashed",
};
