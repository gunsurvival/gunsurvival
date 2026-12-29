import { type Field, type Kind, type Numbered, Prediction, round, type Snapshot, Timeline } from "@gunsurvival/netcode";
import { type Bullet, Bullets, COMPENSATED_TICKS, type Effect } from "./bullets";
import { type Entities, Gun, type Happening, type Player, type Self } from "./entities";
import { bleeds, type Laws } from "./laws";
import { CRATE_RADIUS, type Input, PLAYER_RADIUS, type Point, type Rules } from "./rules";

/** What the server said about this room when the player joined. */
type Room = { player: number; tickRate: number; inputFields: Field[]; kinds: Kind[] };

/** What the player holds and points at. */
export type Controls = {
  readonly aim: number;
  /**
   * Everything since the last call, so that a short click is never lost.
   * @param slot which of the two guns is in hand
   */
  read(slot: number): Input;
};

type Seen = Omit<Entities, "self" | "focus" | "bullet" | "happening">;

export type Frame = { [Name in keyof Seen]: Seen[Name][] } & {
  /** To send, with what was on screen at the time. */
  inputs: Numbered<Input>[];
  saw: number;
  camera: Point;
  dark: boolean;
  /** Time stands still for all but a few. */
  still: boolean;
  /** The player's own character, dead or alive. Undefined while watching. */
  self: Self | undefined;
  bullets: Bullet[];
  effects: Effect[];
  /** What was not there yet in the last frame. */
  happenings: Happening[];
};

// A character that the server puts further away than this was moved on purpose.
const MAX_SLIDE = 200;
// Bullets do not run further ahead than this, whatever the connection.
const MAX_LEAD_TICKS = 40;

const GRAVE_RADIUS = 34;

/** The world as this player sees it: their own character right now, everyone else slightly in the past. */
export class Match {
  readonly selfId: number;
  private readonly others: Timeline<Entities>;
  private readonly bullets: Bullets;
  private aim = 0;
  private self: Prediction<Self, Input> | undefined;
  private newest = { tick: 0, inputSeq: 0 };
  private fired: number[] = [];
  private healths = new Map<number, number>();
  private heard = new Set<number>();

  constructor(
    private readonly room: Room,
    private readonly rules: Rules,
    private readonly laws: Laws,
  ) {
    this.selfId = room.player;
    this.others = new Timeline(room.tickRate, room.kinds);
    this.bullets = new Bullets(rules, room.player);
  }

  receive(snapshot: Snapshot<Entities>, now: number) {
    this.others.push(snapshot, now);
    this.newest = snapshot;
    this.rules.setCrates(snapshot.entities.crate);
    const [own] = snapshot.entities.self;
    if (!own) return;
    this.self ??= this.predict(own, now);
    const revived = own.health > 0 && this.self.state(now).health === 0;
    this.self.reconcile(own, snapshot.inputSeq, now, revived);
  }

  /** Call once per drawn frame. */
  frame(now: number, controls: Controls): Frame {
    const seen = this.others.sample(now);
    const saw = this.others.tick;
    const still = seen?.focus[0]?.still === 1;
    // From here on the server says where these are.
    if (still) this.bullets.forgetOwn();
    const inputs =
      this.self?.advance(
        now,
        () => controls.read(this.self?.state(now).slot ?? 0),
        (seq, player) => {
          if (this.fired.length > 0 && !still && !this.laws.isHeldBack(heldGun(player)))
            this.bullets.fire(seq, player, this.fired, heldGun(player));
        },
      ) ?? [];
    // Aim follows the mouse at once, not once per tick.
    const own = this.self?.state(now);
    const self = own && { ...own, aim: still && own.frozen === 1 ? this.aim : controls.aim };
    this.aim = self?.aim ?? 0;
    const alive = self && self.health > 0 ? self : undefined;

    const player = (seen?.player ?? []).filter((p) => p.id !== this.selfId);
    const { crate = [], grave = [], item = [], beast = [], sign = [], beacon = [], zone = [] } = seen ?? {};
    const { bullets, effects } = this.bullets.frame(seen?.bullet ?? [], {
      ownTick: this.self?.tick(now) ?? 0,
      seenTick: saw,
      lead: this.lead(now),
      still,
      self: alive && { x: alive.x, y: alive.y, radius: (PLAYER_RADIUS * alive.size) / 100 },
      targets: [
        ...player.map(asTarget),
        ...beast.map((b) => ({ x: b.x, y: b.y, radius: this.laws.radiusOf(b), flesh: bleeds(b) })),
        ...crate.map(({ x, y }) => ({ x, y, radius: CRATE_RADIUS, flesh: false })),
        ...grave.map(({ x, y }) => ({ x, y, radius: GRAVE_RADIUS, flesh: false })),
      ],
    });
    const camera = alive ?? seen?.focus[0] ?? { x: this.rules.mapSize / 2, y: this.rules.mapSize / 2 };
    // On a slow connection nobody can tell whether a bullet hits before the server says so.
    const wounds = this.newWounds([...player, ...beast]);
    if (this.lead(now) > COMPENSATED_TICKS) effects.push(...wounds);
    const happenings = this.newHappenings(seen?.happening ?? []);
    return {
      ...{ inputs, saw, self, player, crate, grave, item, beast, sign, beacon, zone, bullets, effects, happenings },
      camera: { x: camera.x, y: camera.y },
      dark: seen?.focus[0]?.dark === 1,
      still,
    };
  }

  private newWounds(seen: (Point & { id: number; health: number })[]): Effect[] {
    const wounded = seen.filter(({ id, health }) => health < (this.healths.get(id) ?? 0));
    this.healths = new Map(seen.map(({ id, health }) => [id, health]));
    return wounded.map(({ x, y }) => ({ kind: "hit", x, y, angle: 0, gun: Gun.None, own: false }));
  }

  private newHappenings(listed: Happening[]): Happening[] {
    const fresh = listed.filter(({ id }) => !this.heard.has(id));
    this.heard = new Set(listed.map(({ id }) => id));
    return fresh;
  }

  /** How many ticks the player's own character is ahead of the world on screen. */
  private lead(now: number) {
    if (!this.self) return 0;
    // The server plays the inputs it has not reported yet one per tick from there on.
    const present = this.newest.tick + this.self.tick(now) - this.newest.inputSeq;
    return Math.max(0, Math.min(present - this.others.tick, MAX_LEAD_TICKS));
  }

  private predict(start: Self, now: number) {
    const { tickRate, inputFields } = this.room;
    return new Prediction<Self, Input>(
      {
        tickRate,
        step: (before, input) => {
          this.fired = [];
          if (before.health === 0) return before;
          const { player, fired } = this.rules.step(before, input);
          this.fired = fired;
          return player;
        },
        round: (input) => round(inputFields, input),
        smooth: ["x", "y"],
        maxSlide: MAX_SLIDE,
      },
      start,
      now,
    );
  }
}

export function heldGun({ slot, gun0, gun1 }: Self): number {
  return slot === 0 ? gun0 : gun1;
}

const asTarget = ({ x, y, boxed, size, protected: safe }: Player) => ({
  ...{ x, y, radius: (PLAYER_RADIUS * size) / 100 },
  flesh: boxed === 0 && safe === 0,
});
