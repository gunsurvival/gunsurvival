import { el } from "./dom";
import { phraseNodes } from "./phrase";
import type { Phrase } from "./words";

const SHOWN = 3;
const LINE_MS = 5000;
const FADE_MS = 400;

/** Who died lately, and how. */
export class Feed {
  readonly root = el("ol.feed", { role: "log" });

  /** @param mine whether it is about the player */
  add(phrase: Phrase, mine: boolean) {
    const line = el(mine ? "li.panel.mine" : "li.panel", {}, el("span", {}, ...phraseNodes(phrase)));
    this.root.append(line);
    while (this.root.childElementCount > SHOWN) this.root.firstElementChild?.remove();
    setTimeout(() => line.classList.add("old"), LINE_MS);
    setTimeout(() => line.remove(), LINE_MS + FADE_MS);
  }
}
