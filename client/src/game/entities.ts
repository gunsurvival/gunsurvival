import type { Point, Predicted } from "./rules";

// What the server sends, by the names in server/internal/match/fields.go. The numbers of guns,
// items, creatures and happenings are those of server/internal/{rules,game}. Flags are 0 or 1.

/** Only the player themselves gets this. */
export type Self = Predicted & {
  id: number;
  /** 0 is dead. */
  health: number;
  painted: number;
  crowned: number;
  hidden: number;
  /** Ticks until coming back, while dead. */
  respawn: number;
};

export type Player = Point & {
  id: number;
  aim: number;
  health: number;
  gun: number;
  protected: number;
  boxed: number;
  painted: number;
  crowned: number;
};

/** A bullet: where and when it began, never where it is. */
export type BulletRecord = Point & {
  id: number;
  angle: number;
  gun: number;
  /** The player who fired it, 0 for a creature. */
  owner: number;
  /** The tick of its birth, modulo BORN_WRAPS in bullets.ts. */
  born: number;
  /** After how many ticks it ended, 0 while it flies. */
  ended: number;
};

export type Crate = Point & { id: number };
export type Grave = Point & { id: number; owner: number; epitaph: number };
export type Item = Point & { id: number; kind: number; gun: number };
export type Beast = Point & { id: number; kind: number; aim: number; health: number };
export type Happening = Point & { id: number; what: number };

/** Every kind of entity that the server sends. */
export type Entities = {
  self: Self;
  focus: Point & { id: number };
  player: Player;
  bullet: BulletRecord;
  crate: Crate;
  grave: Grave;
  item: Item;
  beast: Beast;
  happening: Happening;
};

export const Gun = {
  None: 0,
  Revolver: 1,
  AK47: 2,
  Shotgun: 3,
  AWP: 4,
  Uzi: 5,
  Gatling: 6,
  Bazooka: 7,
  PaintGun: 8,
} as const;

export const ItemKind = { Ammo: 0, Medkit: 1, Gun: 2, Box: 3 } as const;

export const BeastKind = { Wolf: 0, Spider: 1, Clown: 2, Runaway: 3 } as const;

export const What = {
  Explosion: 0,
  Rustle: 1,
  Taunt: 2,
  CrateHit: 3,
  CrateBroke: 4,
  Pickup: 5,
  Bite: 6,
  Splat: 7,
  Howl: 8,
  Honk: 9,
  Death: 10,
  Squeal: 11,
} as const;
