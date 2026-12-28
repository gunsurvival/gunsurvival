import { Container, Graphics, Text } from "pixi.js";
import type { Point } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { OUTLINE } from "./palette";

const FROM_EDGE = 74;
const FROM_BOTTOM = 175; // above the HUD

export type BeaconLook = Point & { id: number; name: string; color: number };

/** Points at something beyond the edge of the screen. */
export class BeaconView implements EntityView<BeaconLook> {
  readonly root = new Container();
  private readonly arrow = new Graphics()
    .poly([34, 0, -14, -24, -4, 0, -14, 24])
    .fill(0xffffff)
    .stroke({ width: 6, color: OUTLINE, join: "round" });
  private readonly label = new Text({
    style: {
      ...{ fontFamily: "Bungee, sans-serif", fontSize: 15, fill: 0xffffff },
      stroke: { color: OUTLINE, width: 5, join: "round" },
    },
    anchor: 0.5,
  });

  constructor() {
    this.label.y = 36;
    this.root.addChild(this.arrow, this.label);
  }

  /** @param at on the screen, from its middle */
  update({ x, y, name, color }: BeaconLook) {
    const halfWidth = innerWidth / 2 - FROM_EDGE;
    const halfHeight = innerHeight / 2 - (y > 0 ? FROM_BOTTOM : FROM_EDGE);
    const beyond = Math.max(Math.abs(x) / halfWidth, Math.abs(y) / halfHeight);
    this.root.visible = beyond > 1;
    this.root.position.set(x / beyond, y / beyond);
    this.arrow.rotation = Math.atan2(y, x);
    this.arrow.tint = this.label.tint = color;
    if (this.label.text !== name) this.label.text = name;
  }
}
