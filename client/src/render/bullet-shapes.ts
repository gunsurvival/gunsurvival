import { Graphics, GraphicsContext } from "pixi.js";
import { Gun } from "../game/entities";
import { OUTLINE } from "./palette";

// Bullets are drawn here rather than taken from pictures, so that they stay sharp at any size.
// Each points to the right, with its middle at 0, 0.

export type BulletShape = {
  body: GraphicsContext;
  /** Of the streak behind it. */
  tail: { length: number; width: number; color: number };
};

const BRASS = 0xf2b632;
const COPPER = 0xd9702f;
const STEEL = 0xc9d1d9;

/** A cartridge with its nose in another colour, like everything else with a thick outline. */
function round(length: number, width: number, colors: { body: number; nose: number }, point = 0.45): GraphicsContext {
  const [half, side, neck] = [length / 2, width / 2, length * (0.5 - point)];
  return new GraphicsContext()
    .moveTo(-half, -side)
    .lineTo(neck, -side)
    .quadraticCurveTo(half, -side * 0.9, half, 0)
    .quadraticCurveTo(half, side * 0.9, neck, side)
    .lineTo(-half, side)
    .closePath()
    .fill(colors.nose)
    .stroke({ width: 3.5, color: OUTLINE, join: "round" })
    .rect(-half, -side, half + neck, width)
    .fill(colors.body)
    .rect(-half + 1, -side + 1, half + neck - 1, width * 0.28)
    .fill({ color: 0xffffff, alpha: 0.5 })
    .moveTo(neck, -side)
    .lineTo(neck, side)
    .stroke({ width: 2, color: OUTLINE });
}

function pellet(radius: number): GraphicsContext {
  return new GraphicsContext()
    .circle(0, 0, radius)
    .fill(STEEL)
    .stroke({ width: 3, color: OUTLINE })
    .circle(-radius * 0.3, -radius * 0.35, radius * 0.3)
    .fill(0xffffff);
}

/** It has a face. It is not happy about where it is going. */
function rocket(): GraphicsContext {
  const outline = { width: 4, color: OUTLINE, join: "round" } as const;
  return new GraphicsContext()
    .poly([-34, -20, -14, -10, -14, 10, -34, 20, -26, 0])
    .fill(0xe5484d)
    .stroke(outline)
    .roundRect(-28, -11, 44, 22, 5)
    .fill(0x7f9a4c)
    .stroke(outline)
    .moveTo(15, -11)
    .quadraticCurveTo(38, -8, 38, 0)
    .quadraticCurveTo(38, 8, 15, 11)
    .closePath()
    .fill(0xe5484d)
    .stroke(outline)
    .rect(-24, -8, 36, 5)
    .fill({ color: 0xffffff, alpha: 0.3 })
    .circle(6, -5, 5.5)
    .circle(6, 5, 5.5)
    .fill(0xffffff)
    .stroke({ width: 2, color: OUTLINE })
    .circle(8, -4, 2.2)
    .circle(8, 4, 2.2)
    .fill(OUTLINE);
}

/** Drawn in white, for a tint. */
function blob(): GraphicsContext {
  return new GraphicsContext()
    .moveTo(-19, 0)
    .bezierCurveTo(-10, -4, -6, -11, 3, -11)
    .bezierCurveTo(19, -11, 19, 11, 3, 11)
    .bezierCurveTo(-6, 11, -10, 4, -19, 0)
    .fill(0xffffff)
    .stroke({ width: 3, color: OUTLINE })
    .circle(-25, 2, 3)
    .fill(0xffffff);
}

const shapes: Record<number, BulletShape> = {
  [Gun.Revolver]: {
    body: round(26, 13, { body: BRASS, nose: COPPER }, 0.4),
    tail: { length: 74, width: 9, color: 0xffd27a },
  },
  [Gun.AK47]: {
    body: round(30, 10, { body: BRASS, nose: 0xc4502b }, 0.55),
    tail: { length: 96, width: 7, color: 0xffb75c },
  },
  [Gun.Shotgun]: { body: pellet(6), tail: { length: 40, width: 7, color: 0xf3e3c4 } },
  [Gun.AWP]: {
    body: round(44, 11, { body: BRASS, nose: 0x46b36b }, 0.6),
    tail: { length: 300, width: 9, color: 0xb8ffd0 },
  },
  [Gun.Uzi]: {
    body: round(20, 9, { body: 0xffe08a, nose: BRASS }, 0.45),
    tail: { length: 60, width: 6, color: 0xffe9a8 },
  },
  [Gun.Gatling]: {
    body: round(22, 9, { body: COPPER, nose: 0xffe08a }, 0.5),
    tail: { length: 84, width: 6, color: 0xff9a4a },
  },
  [Gun.Bazooka]: { body: rocket(), tail: { length: 58, width: 20, color: 0xff9a3c } },
  [Gun.PaintGun]: { body: blob(), tail: { length: 34, width: 12, color: 0xffffff } },
};

const revolver = shapes[Gun.Revolver] as BulletShape;

export function bulletShape(gun: number): BulletShape {
  return shapes[gun] ?? revolver;
}

/** One cartridge, for a pile of them. */
export function cartridge(): Graphics {
  return new Graphics(revolver.body);
}
