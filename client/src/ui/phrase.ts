import { el } from "./dom";
import type { Phrase } from "./words";

/** Names stand out. They come from strangers, so they are text and never HTML. */
export function phraseNodes(phrase: Phrase): (Node | string)[] {
  return phrase.map(({ text, name }) => (name ? el("b", {}, text) : text));
}
