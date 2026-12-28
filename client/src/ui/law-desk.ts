import { pictureOf } from "../assets/looks";
import type { Self } from "../game/entities";
import { type Law, type Laws, type PullRequest, PullRequestState } from "../game/laws";
import { el, setClass, setHidden, setText } from "./dom";
import { pick, wishes } from "./words";

const MAX_WISH = 300; // maxWish in server/internal/match/laws.go
const RECENT_MS = 9000;

export type LawDeskOptions = {
  selfId: number;
  laws: Laws;
  /** 0 if nobody on the server writes laws. */
  lawCost: number;
  revertCost: number;
  onPropose(text: string): void;
  onRevert(law: number): void;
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
    ...{ "aria-label": "Your law", maxlength: String(MAX_WISH), rows: "3", spellcheck: "false" },
  });
  private readonly submit = el("button.button", { type: "submit" }, el("span", {}, "Open PR"));
  private readonly hint = el("p.hint");
  readonly dialog: HTMLElement;
  private readonly pulls = new Map<number, Fold>();
  private self: Self | undefined;

  constructor(private readonly options: LawDeskOptions) {
    const form = el("form", {}, this.wish, el("div.send", {}, this.hint, this.submit));
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      this.propose();
    });
    this.dialog = el(
      "section.panel.law-dialog",
      { hidden: true, role: "dialog", "aria-label": "Change the rules" },
      el("h2", {}, "Change the rules"),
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
    this.summary.replaceChildren(...list.map((law) => this.lineOf(law)));
  }

  /** How it goes with a wish. */
  follow({ id, authorId, author, text, state, comment }: PullRequest) {
    let pull = this.pulls.get(id);
    if (!pull) {
      pull = new Fold();
      this.pulls.set(id, pull);
      this.progress.append(pull.root);
    }
    const over = state !== PullRequestState.Open && state !== PullRequestState.Reviewing;
    const badge = badges[state] ?? "";
    pull.root.className = `panel ${over ? "over" : "working"} ${badge}`;
    pull.title.replaceChildren(el("i.badge", {}, badge), text);
    pull.more.replaceChildren(`${author}: ${text}`, el("p.about", {}, comment));
    // Why not is worth knowing for whoever asked.
    if (state === PullRequestState.Closed && authorId === this.options.selfId) pull.details.open = true;
    if (over) {
      const { root } = pull;
      this.pulls.delete(id);
      setTimeout(() => root.remove(), RECENT_MS);
    }
  }

  private lineOf({ id, icon, name, text, author, authorId }: Law): HTMLElement {
    const own = authorId === this.options.selfId;
    const button = el("button", { type: "button" }, own ? "Revert" : `Revert (${this.options.revertCost} points)`);
    button.addEventListener("click", () => this.options.onRevert(id));
    const { root, title, more } = new Fold();
    root.className = "panel";
    title.append(el("img.icon", { src: pictureOf(icon), alt: "" }), name);
    more.append(text, el("p.about", {}, `by ${author}`), button);
    return root;
  }

  private propose() {
    const text = this.wish.value.trim();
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
  }

  private toggle() {
    if (!this.dialog.hidden) {
      this.close();
      return;
    }
    setHidden(this.dialog, false);
    this.wish.placeholder = pick(wishes);
    this.explain();
    this.wish.focus();
  }

  private close() {
    setHidden(this.dialog, true);
    this.wish.blur();
  }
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
  [PullRequestState.Merged]: "merged",
  [PullRequestState.Closed]: "closed",
  [PullRequestState.Reverted]: "reverted",
};
