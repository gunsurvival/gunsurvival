import { ItemKind } from "../game/entities";
import type { Laws } from "../game/laws";
import type { Frame } from "../game/match";
import { PLAYER_RADIUS } from "../game/rules";
import { el, setHidden, setText } from "./dom";
import { gunName, runtimeOf } from "./words";

export const ITEM_RADIUS = 26;

/** Says what the E key would do here. */
export class Prompt {
  private readonly text = el("span");
  readonly root = el("div.panel.prompt", { hidden: true }, el("kbd.key", {}, "E"), this.text);

  constructor(private readonly laws: Laws) {}

  show(frame: Frame) {
    const offer = offerOf(frame, this.laws);
    setHidden(this.root, offer === undefined);
    if (offer) setText(this.text, offer);
  }
}

function offerOf({ self, item }: Frame, laws: Laws): string | undefined {
  if (!self || self.boxed) return undefined;
  for (const { x, y, kind, which } of item) {
    if (Math.hypot(x - self.x, y - self.y) > PLAYER_RADIUS + ITEM_RADIUS) continue;
    if (kind === ItemKind.Box) return "Wear the box";
    if (kind === ItemKind.Sudo) return "sudo make me immortal";
    const carried = [self.gun0, self.gun1];
    // Anything else is picked up without asking.
    if (kind === ItemKind.Gun && !carried.includes(0) && !carried.includes(which))
      return `Swap for ${gunName(which, laws)}`;
    if (kind === ItemKind.Runtime && self.runtime !== 0 && self.runtime !== which)
      return `Rewrite it in ${runtimeOf(which).name}`;
  }
  return undefined;
}
