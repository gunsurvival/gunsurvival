import { Container, Graphics, Text } from "pixi.js";
import type { Point } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { OUTLINE } from "./palette";

const FROM_EDGE = 74;

/** Points at somebody beyond the edge of the screen. */
export class BeaconView implements EntityView<Point & { name: string }> {
  readonly root = new Container();
  private readonly arrow = new Graphics()
    .poly([34, 0, -14, -24, -4, 0, -14, 24])
    .fill(0xffd23f)
    .stroke({ width: 6, color: OUTLINE, join: "round" });
  private readonly label = new Text({
    style: {
      ...{ fontFamily: "Bungee, sans-serif", fontSize: 15, fill: 0xffd23f },
      stroke: { color: OUTLINE, width: 5, join: "round" },
    },
    anchor: 0.5,
  });

  constructor() {
    this.label.y = 36;
    this.root.addChild(this.arrow, this.label);
  }

  /** @param at on the screen, from its middle */
  update({ x, y, name }: Point & { name: string }) {
    const halfWidth = innerWidth / 2 - FROM_EDGE;
    const halfHeight = innerHeight / 2 - FROM_EDGE;
    const beyond = Math.max(Math.abs(x) / halfWidth, Math.abs(y) / halfHeight);
    this.root.visible = beyond > 1;
    this.root.position.set(x / beyond, y / beyond);
    this.arrow.rotation = Math.atan2(y, x);
    if (this.label.text !== name) this.label.text = name;
  }
}
