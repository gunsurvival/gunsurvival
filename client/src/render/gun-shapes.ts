import { GraphicsContext } from "pixi.js";
import { Gun } from "../game/entities";
import { OUTLINE } from "./palette";

// Guns in somebody's hands, seen from above. Each points to the right, with the hand that
// pulls the trigger at 0, 0.

export type GunShape = {
  body: GraphicsContext;
  /** Where the other hand holds it, if there is one. */
  front: number | undefined;
  /** How far it jumps back with a shot. */
  kick: number;
};

const LINE = { width: 3, color: OUTLINE, join: "round" } as const;
const STEEL = 0xa3adb5;
const DARK = 0x68727b;
const LIGHT = 0xc9d1d9;
const WOOD = 0xb8621f;
const HONEY = 0xe9a13b;

type Part = [from: number, to: number, width: number, color: number, round?: number];

/** Boxes along the barrel, the first at the bottom. */
function build(parts: Part[]): GraphicsContext {
  const context = new GraphicsContext();
  for (const [from, to, width, color, round = 2] of parts)
    context
      .roundRect(from, -width / 2, to - from, width, round)
      .fill(color)
      .stroke(LINE);
  return context;
}

function gatling(): GraphicsContext {
  const context = build([
    [-22, 4, 13, DARK],
    [24, 84, 20, DARK],
  ]);
  // Six barrels, of which three are on top.
  for (const y of [-6.5, 0, 6.5]) context.rect(26, y - 2, 60, 4).fill(LIGHT);
  for (const x of [44, 66]) context.roundRect(x, -12, 6, 24, 2).fill(STEEL).stroke(LINE);
  return context
    .circle(8, 0, 19)
    .fill(STEEL)
    .stroke(LINE)
    .circle(8, 0, 9)
    .fill(HONEY)
    .stroke(LINE)
    .roundRect(-4, 15, 24, 15, 3)
    .fill(0x4a6b3a)
    .stroke(LINE);
}

function paintGun(): GraphicsContext {
  return build([
    [-16, 6, 11, DARK],
    [0, 34, 15, 0xf4efe2, 5],
    [30, 54, 9, STEEL],
    [48, 58, 16, 0xe85dc0, 4],
  ])
    .circle(14, 0, 14)
    .fill(0xd9f2fb)
    .stroke(LINE)
    .circle(9, -4, 4)
    .fill(0xed1c24)
    .circle(18, -5, 4)
    .fill(0xffd23f)
    .circle(12, 5, 4)
    .fill(0x22b14c)
    .circle(20, 4, 4)
    .fill(0x1f9fd0);
}

const shapes: Record<number, GunShape> = {
  [Gun.Revolver]: {
    body: build([
      [-12, 6, 11, HONEY, 5],
      [14, 46, 7, STEEL],
      [3, 20, 15, LIGHT, 4],
      [5, 18, 3, STEEL, 0],
      [42, 47, 3, OUTLINE, 0],
    ]),
    front: undefined,
    kick: 9,
  },
  [Gun.AK47]: {
    body: build([
      [-38, -6, 11, HONEY, 4],
      [44, 78, 5, DARK],
      [-8, 26, 13, DARK],
      [22, 50, 11, HONEY, 3],
      [-2, 18, 5, STEEL],
      [70, 76, 9, DARK],
    ]),
    front: 36,
    kick: 6,
  },
  [Gun.Shotgun]: {
    body: build([
      [-36, -4, 12, WOOD, 4],
      [18, 72, 5, DARK],
      [-6, 24, 13, STEEL],
      [22, 70, 9, DARK],
      [30, 50, 15, WOOD, 4],
    ]),
    front: 40,
    kick: 16,
  },
  [Gun.AWP]: {
    body: build([
      [-44, 2, 14, 0x5f7d46, 4],
      [44, 100, 5, DARK],
      [-6, 46, 13, 0x5f7d46, 3],
      [92, 104, 10, DARK],
      [-2, 34, 9, OUTLINE, 4],
      [-6, 4, 13, DARK, 4],
      [28, 38, 13, DARK, 4],
    ])
      .rect(36, -4, 3, 8)
      .fill(0x8fd8ff),
    front: 44,
    kick: 20,
  },
  [Gun.Uzi]: {
    body: build([
      [-24, -4, 5, DARK],
      [26, 40, 5, DARK],
      [-10, 30, 14, DARK, 3],
      [-2, 20, 4, STEEL],
    ]),
    front: undefined,
    kick: 5,
  },
  [Gun.Gatling]: { body: gatling(), front: 30, kick: 4 },
  [Gun.Bazooka]: {
    body: build([
      [-56, 74, 17, 0x4f9a54, 4],
      [-66, -52, 25, DARK, 4],
      [70, 84, 24, DARK, 4],
      [-30, -22, 20, HONEY],
      [44, 52, 20, HONEY],
      [4, 20, 9, DARK],
    ]),
    front: 32,
    kick: 22,
  },
  [Gun.PaintGun]: { body: paintGun(), front: undefined, kick: 5 },
};

export function gunShape(gun: number): GunShape | undefined {
  return shapes[gun];
}
