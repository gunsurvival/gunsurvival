import { pictureOf } from "../assets/looks";
import type { Law } from "../game/laws";
import { readingOf, type Word } from "../game/reading";
import { el } from "./dom";

const TEETH = 22;
const PART_MS = 600;
const PATIENCE_MS = 6000; // for the law, once the world stands

export type Change = {
  law: Law;
  /** What was in force until now. */
  before: Law[];
  after: Law[];
  cost: number;
  /** How long the world still stands, in seconds. */
  halted: number;
  /** Runs when the world is back. */
  onEnd: () => void;
};

/**
 * A new law. The server halts the world for it, and two slabs of ink close over the screen.
 * Only then the server changes the world, and the law is written on the ink, under those that
 * are in force already, a word at a time (game/reading.ts). The rest of the timing is in ui.css, and
 * that of the sound in audio/sounds.ts.
 */
export class Decree {
  readonly root = el("div", { role: "status" });
  private scene: HTMLElement | undefined;
  private timers: number[] = [];
  /** Where somebody was typing. */
  private interrupted: Element | null = null;
  private onEnd: (() => void) | undefined;

  /** The world has stopped. */
  open() {
    this.end();
    this.interrupted = document.activeElement;
    this.scene = el("div.decree", {}, slab("up"), slab("down"));
    this.root.replaceChildren(this.scene);
    this.endAfter(PATIENCE_MS);
  }

  private endAfter(ms: number) {
    for (const timer of this.timers) clearTimeout(timer);
    this.timers = [
      window.setTimeout(() => this.scene?.classList.add("over"), ms - PART_MS),
      window.setTimeout(() => this.end(), ms),
    ];
  }

  /** The law is in force. Without open before, it is only a repaired one. */
  write({ law, before, after, cost, halted, onEnd }: Change) {
    if (!this.scene) return;
    this.endAfter(halted * 1000);
    const { text, clauses, signed, stamp } = readingOf(law, halted);
    this.scene.style.setProperty("--signed", `${signed}s`);
    this.scene.style.setProperty("--stamp", `${stamp}s`);
    this.onEnd = onEnd;
    const others = before.filter(({ id }) => id !== law.id);
    this.scene.append(
      el(
        "article.rules",
        {},
        el(
          "ol.old-rules",
          {},
          ...others.map(({ id, name }) =>
            el(
              after.some((other) => other.id === id) ? "li" : "li.repealed",
              {},
              el("b.rule-id", {}, String(id)),
              name,
            ),
          ),
        ),
        el("b.number", {}, String(law.id)),
        el(
          "div.rule",
          {},
          el("p.kicker", {}, "A rule has been added"),
          el("h2", {}, law.name),
          el("p.text", {}, ...text.flatMap(written)),
          el("ol.clauses", {}, ...clauses.map(clauseOf)),
          el("p.signed", {}, "Wished for by ", el("b", {}, law.author), `, who paid ${cost} points`),
        ),
        el("div.emblem", {}, el("img", { src: pictureOf(law.icon), alt: "" }), el("span.stamp", {}, "In force")),
      ),
    );
  }

  /** At once, also if nothing came of the law. */
  end() {
    for (const timer of this.timers) clearTimeout(timer);
    if (!this.scene) return;
    this.scene.remove();
    this.scene = undefined;
    this.onEnd?.();
    this.onEnd = undefined;
    if (this.interrupted instanceof HTMLTextAreaElement) this.interrupted.focus();
  }
}

function clauseOf(words: Word[]): HTMLElement {
  const clause = el("li", {}, ...words.flatMap(written));
  clause.style.animationDelay = `${words[0]?.at ?? 0}s`;
  return clause;
}

function written({ text, at }: Word): (HTMLElement | string)[] {
  const word = el("span.word", {}, text);
  word.style.animationDelay = `${at}s`;
  return [word, " "];
}

/** Torn where it meets the other one, like the edge of the forest. */
function slab(side: "up" | "down"): HTMLElement {
  const teeth = Array.from({ length: TEETH + 1 }, (_, i) => {
    const depth = 100 - (i % 2) * 5 - Math.random() * 3;
    return `${(i / TEETH) * 100}% ${side === "up" ? depth : 100 - depth}%`;
  });
  const far = side === "up" ? "0%" : "100%";
  const slab = el(`i.slab.${side}`);
  slab.style.clipPath = `polygon(0% ${far}, ${teeth.join(", ")}, 100% ${far})`;
  return slab;
}
