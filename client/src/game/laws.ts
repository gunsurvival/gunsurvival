import { type Beast, BeastKind, beastRadius } from "./entities";
import { PLAYER_RADIUS, type Rules } from "./rules";

// Laws are rules that players add while the game runs: server/internal/law. The server says
// what the game is like with all of them, and this keeps it.
//
// A look is how something is drawn: an emoji or a short text, "sprite:<name>" for a picture
// that the client has, or "pic:<id>" for one that the server has. "" is as always.

export type Law = {
  id: number;
  icon: string;
  name: string;
  text: string;
  author: string;
  authorId: number;
  secondsLeft: number;
  /** The details, if there are any. */
  clauses: string[];
};
export type GunLook = { kind: number; name: string; held: string; bullet: string };
export type CreatureLook = { kind: number; name: string; look: string; radius: number; turns: boolean };

/** What everybody sees the game through. */
export type Screen = { turn: number; flip: boolean; zoom: number; filter: string; color: string; wobble: number };

/** Everything that the laws changed. */
export type Rulebook = {
  laws: Law[];
  /** Numbers for the shared rules, by their place. */
  tuning: { [at: number]: number };
  guns: GunLook[];
  creatures: CreatureLook[];
  looks: { [thing: string]: string };
  screen?: Screen | undefined;
  flat: boolean;
  bare: boolean;
  /** Guns that a law keeps from shooting now and then, so only the server knows. */
  heldBack: number[];
};

export const PullRequestState = { Open: 1, Reviewing: 2, Merged: 3, Closed: 4, Reverted: 5, Enacting: 6 } as const;

/** A wish of a player, on its way to become a law. */
export type PullRequest = {
  id: number;
  authorId: number;
  author: string;
  text: string;
  state: number;
  comment: string;
  law: string;
  /** What others could wish for next. */
  ideas: string[];
  /** How long the world stands still from now on, in seconds. */
  halted: number;
};

const PLAIN: Screen = { turn: 0, flip: false, zoom: 1, filter: "none", color: "", wobble: 0 };

/** The laws in force, and what they made of the game. */
export class Laws {
  list: Law[] = [];
  /** How this player stands in each law, by its ID. */
  readonly status = new Map<number, string>();
  screen: Screen = PLAIN;
  flat = false;
  bare = false;
  /** Goes up whenever something may look different. */
  version = 0;
  private looks: Rulebook["looks"] = {};
  private heldBack: number[] = [];
  private guns = new Map<number, GunLook>();
  private creatures = new Map<number, CreatureLook>();
  private readonly words = new Map<number, string>();

  /** @param tuning the numbers of the shared rules without any law */
  constructor(
    private readonly rules: Rules,
    private readonly tuning: number[],
  ) {}

  update(book: Rulebook) {
    this.rules.tune(this.tuning.map((number, i) => book.tuning[i] ?? number));
    this.list = book.laws;
    this.screen = book.screen ?? PLAIN;
    this.flat = book.flat;
    this.bare = book.bare;
    this.heldBack = book.heldBack;
    this.looks = book.looks;
    this.guns = new Map(book.guns.map((gun) => [gun.kind, gun]));
    this.creatures = new Map(book.creatures.map((creature) => [creature.kind, creature]));
    this.version++;
  }

  /** Snapshots only have numbers. These are the texts that they stand for. */
  learn(words: { [number: number]: string }) {
    for (const [number, text] of Object.entries(words)) this.words.set(Number(number), text);
  }

  word(number: number): string {
    return this.words.get(number) ?? "";
  }

  look(thing: string): string {
    return this.looks[thing] ?? "";
  }

  isHeldBack(gun: number): boolean {
    return this.heldBack.includes(gun);
  }

  gun(kind: number): GunLook | undefined {
    return this.guns.get(kind);
  }

  creature(kind: number): CreatureLook | undefined {
    return this.creatures.get(kind);
  }

  /** What bullets hit. */
  radiusOf({ kind, size }: Beast): number {
    return ((this.creature(kind)?.radius ?? beastRadius[kind] ?? PLAYER_RADIUS) * size) / 100;
  }

  /** Where aiming at an angle on the screen points to in the world. */
  toWorld(angle: number): number {
    const { turn, flip } = this.screen;
    return flip ? Math.PI - (angle - turn) : angle - turn;
  }
}

/** Crates do not bleed. */
export const bleeds = ({ kind }: Beast) => kind !== BeastKind.Runaway;
