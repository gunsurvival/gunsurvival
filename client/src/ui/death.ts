import type { Self } from "../game/entities";
import { TICKS_PER_SECOND } from "../game/rules";
import { el, setHidden, setText } from "./dom";
import { phraseNodes } from "./phrase";
import { consolations, type Phrase, pick } from "./words";

/** While the player is dead. */
export class Death {
  private readonly verdict = el("p.verdict.outlined");
  private readonly consolation = el("span");
  private readonly seconds = el("strong");
  readonly root = el(
    "div.death",
    { hidden: true },
    el("div.wasted", {}, el("span", {}, "Wasted")),
    this.verdict,
    el("p.back.outlined", {}, this.consolation, this.seconds),
  );

  /** What the player died of. It can arrive before or after the death itself. */
  explain(phrase: Phrase) {
    this.verdict.replaceChildren(...phraseNodes(phrase));
    this.consolation.textContent = pick(consolations);
  }

  show({ health, respawn }: Self) {
    setHidden(this.root, health > 0);
    if (health === 0) setText(this.seconds, String(Math.max(1, Math.ceil(respawn / TICKS_PER_SECOND))));
  }
}
