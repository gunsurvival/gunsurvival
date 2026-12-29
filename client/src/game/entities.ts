import type { Point, Predicted } from "./rules";

// What the server sends, by the names in server/internal/match/fields.go. Flags are 0 or 1.
// The numbers of guns, items, creatures and so on are the server's: vocabulary.test.ts.

/** What laws did to somebody. The numbers stand for words: see Laws. */
export type Custom = { look: number; label: number; tint: number };

/** Only the player themselves gets this. */
export type Self = Predicted &
  Custom & {
    id: number;
    /** 0 is dead. */
    health: number;
    maxHealth: number;
    painted: number;
    crowned: number;
    /** They can pay for a wish, and everybody knows. */
    wanted: number;
    tracked: number;
    hidden: number;
    /** Ticks until coming back, while dead. */
    respawn: number;
    runtime: number;
    /** Ticks until its power works again. */
    cooldown: number;
    /** A bug sits on the screen. */
    bugged: number;
    /** Ticks left of sudo. */
    root: number;
    /** To pay for laws. */
    points: number;
  };

export type Player = Point &
  Custom & {
    id: number;
    aim: number;
    health: number;
    maxHealth: number;
    gun: number;
    protected: number;
    boxed: number;
    painted: number;
    crowned: number;
    runtime: number;
    root: number;
    /** The player whose name it has: not everybody is who they seem. */
    looks: number;
    /** Percent. */
    size: number;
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
  /** Whether the owner's client drew it already when they pressed the button. */
  fired: number;
};

export type Crate = Point & { id: number };
export type Grave = Point & {
  id: number;
  owner: number;
  epitaph: number /** What is written on it instead. */;
  law: number;
};
export type Item = Point & { id: number; kind: number /** Which gun or runtime. */; which: number };
export type Beast = Point & Custom & { id: number; kind: number; aim: number; health: number; size: number };
/** A circle that some law put on the ground. The color and the label are words. */
export type Zone = Point & { id: number; radius: number; color: number; label: number };
export type Sign = Point & { id: number; closed: number /** Percent. */; read: number };
/** Somebody whom everybody can find, wherever they are: root, or who has a wish. */
export type Beacon = Point & { id: number; player: number; label: number; color: number };
export type Happening = Point & { id: number; what: number };

/** Every kind of entity that the server sends. */
export type Entities = {
  self: Self;
  focus: Point & { id: number; dark: number; still: number };
  player: Player;
  bullet: BulletRecord;
  crate: Crate;
  grave: Grave;
  item: Item;
  beast: Beast;
  happening: Happening;
  sign: Sign;
  beacon: Beacon;
  zone: Zone;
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

export const ItemKind = { Ammo: 0, Medkit: 1, Gun: 2, Box: 3, Runtime: 4, Sudo: 5, Cookie: 6 } as const;

/** Programming languages, as things to have. */
export const Runtime = { None: 0, Go: 1, Java: 2, Node: 3, Python: 4, Rust: 5, PHP: 6 } as const;

export const BeastKind = {
  ...{ Daemon: 0, Crawler: 1, Clown: 2, Runaway: 3 },
  // Programming languages, as animals.
  ...{ Gopher: 4, Goroutine: 5, Cup: 6, Package: 7, Crab: 8, Snake: 9, Elephant: 10 },
  ...{ Pod: 11, Bug: 12 },
} as const;

/** What bullets hit. */
export const beastRadius: Record<number, number> = {
  [BeastKind.Daemon]: 34,
  [BeastKind.Crawler]: 24,
  [BeastKind.Clown]: 40,
  [BeastKind.Runaway]: 42,
  [BeastKind.Gopher]: 36,
  [BeastKind.Goroutine]: 22,
  [BeastKind.Cup]: 44,
  [BeastKind.Package]: 44,
  [BeastKind.Crab]: 38,
  [BeastKind.Snake]: 30,
  [BeastKind.Elephant]: 52,
  [BeastKind.Pod]: 38,
  [BeastKind.Bug]: 20,
};

/** What happens to everybody at once. */
export const Mischief = {
  ...{ NpmInstall: 1, StandUp: 2, OnCall: 3, FridayDeploy: 4, Docker: 5, MergeConflict: 6 },
  ...{ KubectlApply: 7, DarkMode: 8, StopTheWorld: 9, CookieConsent: 10 },
  ...{ DropTable: 12, Sudo: 13, Wish: 14 },
} as const;

export const What = {
  Explosion: 0,
  Rustle: 1,
  Taunt: 2,
  CrateHit: 3,
  CrateBroke: 4,
  Pickup: 5,
  Bite: 6,
  Splat: 7,
  Paged: 8,
  Honk: 9,
  Death: 10,
  Squeal: 11,
  Incoming: 12,
  Poof: 13,
  Reborn: 14,
  Borrowed: 15,
  Restarted: 16,
  Bugged: 17,
  Fixed: 18,
  Regression: 19,
  Answered: 20,
  Duplicate: 21,
  Rooted: 22,
  Smoke: 23,
  Rise: 24,
  Sparkle: 25,
} as const;
