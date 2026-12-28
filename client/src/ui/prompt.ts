import { ItemKind } from "../game/entities";
import type { Frame } from "../game/match";
import { PLAYER_RADIUS } from "../game/rules";
import { el, setHidden, setText } from "./dom";
import { gunName } from "./words";

const REACH = PLAYER_RADIUS + 26; // itemRadius in server/internal/game/item.go

/** Says what the E key would do here. */
export class Prompt {
  private readonly text = el("span");
  readonly root = el("div.panel.prompt", { hidden: true }, el("kbd.key", {}, "E"), this.text);

  show(frame: Frame) {
    const offer = offerOf(frame);
    setHidden(this.root, offer === undefined);
    if (offer) setText(this.text, offer);
  }
}

function offerOf({ self, item }: Frame): string | undefined {
  if (!self || self.boxed) return undefined;
  for (const { x, y, kind, gun } of item) {
    if (Math.hypot(x - self.x, y - self.y) > REACH) continue;
    if (kind === ItemKind.Box) return "Wear the box";
    const carried = [self.gun0, self.gun1];
    // Anything else is picked up without asking.
    if (kind === ItemKind.Gun && !carried.includes(0) && !carried.includes(gun)) return `Swap for ${gunName(gun)}`;
  }
  return undefined;
}
