import { Container, Graphics, Text } from "pixi.js";
import type { Zone } from "../game/entities";
import type { EntityView } from "./entity-layer";
import { OUTLINE } from "./palette";

export type ZoneLook = Zone & { colorText: string; labelText: string };

/** A place where some law does something to whoever is in it. */
export class ZoneView implements EntityView<ZoneLook> {
  readonly root = new Container();
  private readonly area = new Graphics();
  private readonly ring = new Graphics();
  private readonly label = labelText(22);
  private radius = 0;
  private age = 0;

  constructor() {
    this.root.addChild(this.area, this.ring, this.label);
  }

  update({ x, y, radius, colorText, labelText: text }: ZoneLook, elapsed: number) {
    this.root.position.set(x, y);
    if (radius !== this.radius) {
      this.radius = radius;
      this.area.clear().circle(0, 0, radius).fill({ color: 0xffffff, alpha: 0.2 });
      this.ring.clear().circle(0, 0, radius).stroke({ width: 7, color: 0xffffff, alpha: 0.85 });
    }
    this.area.tint = this.ring.tint = colorOf(colorText);
    this.age += elapsed;
    this.ring.scale.set(1 - 0.015 * (1 + Math.sin(this.age / 240)));
    if (this.label.text !== text) this.label.text = text;
  }
}

export function colorOf(text: string): number {
  return /^#[0-9a-f]{6}$/i.test(text) ? Number.parseInt(text.slice(1), 16) : 0xffffff;
}

export function labelText(size: number): Text {
  return new Text({
    style: {
      ...{ fontFamily: "Baloo 2, sans-serif", fontSize: size, fontWeight: "800", fill: 0xffd23f },
      stroke: { color: OUTLINE, width: 5, join: "round" },
    },
    anchor: 0.5,
  });
}
