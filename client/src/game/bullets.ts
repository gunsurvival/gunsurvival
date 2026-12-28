import { PLAYER_RADIUS, type Player, type Point, type Rules } from "./rules";

/** A bullet as the server sends it: where and when it began, never where it is. */
export type BulletRecord = {
  id: number;
  x: number;
  y: number;
  angle: number;
  owner: number;
  /** The tick of its birth, modulo BORN_WRAPS. */
  born: number;
  /** After how many ticks it ended, 0 while it flies. */
  ended: number;
};

/** A bullet to draw. */
export type Bullet = Point & { id: string; angle: number };

/** Something that happened in this frame, for sparks, flashes and sounds. */
export type Effect = Point & { kind: "shot" | "impact" | "hit"; angle: number };

const BORN_WRAPS = 256; // bornWraps in server/internal/match
// Bullets of others catch up with the present over this many ticks.
const CATCH_UP_TICKS = 12;
// The server goes back this far to where a target was on screen (maxBehind in
// server/internal/game), give or take a tick or two. On a slower connection a hit on screen may
// not be one, so then only the server tells.
const COMPENSATED_TICKS = 9 + 2;
// How finely a flight is checked for players in the way, in ticks.
const CHECK_EVERY = 0.25;

type Flight = { path: Point[]; age: number; over: boolean };

/**
 * Draws every bullet from its first tick alone, by the same rules as the server.
 *
 * The player's own bullets fly from the moment of the click, through the world on screen.
 * Those of others appear where their shooter is on screen, slightly in the past, but have
 * to be in the present when they reach the player, who is there. So they fly a
 * little faster at first.
 */
export class Bullets {
  private readonly own = new Map<number, Flight>();
  private readonly others = new Map<number, Flight & { lead: number }>();
  private effects: Effect[] = [];

  constructor(
    private readonly rules: Rules,
    private readonly selfId: number,
  ) {}

  /** @param tick the player's own tick in which it was fired */
  fire(tick: number, { x, y, aim }: Player) {
    const path = this.rules.flight(x, y, aim);
    this.own.set(tick, { path, age: 0, over: false });
    this.effects.push({ kind: "shot", x: path[0]?.x ?? x, y: path[0]?.y ?? y, angle: aim });
  }

  /**
   * @param ownTick the player's own tick on screen
   * @param seen the bullets of the world on screen, as of the tick `seenTick`
   * @param lead how many ticks the player is ahead of that world
   * @param players everyone alive, as on screen
   */
  frame(ownTick: number, seen: BulletRecord[], seenTick: number, lead: number, players: Player[]) {
    const enemies = lead <= COMPENSATED_TICKS ? players.filter((p) => p.id !== this.selfId) : [];
    for (const [tick, flight] of this.own) {
      this.fly(flight, ownTick - tick, enemies);
      if (flight.over) this.own.delete(tick);
    }

    const self = players.filter((p) => p.id === this.selfId);
    const present = new Set<number>();
    for (const bullet of seen) {
      if (bullet.owner === this.selfId) continue;
      present.add(bullet.id);
      const age = modulo(Math.floor(seenTick) - bullet.born, BORN_WRAPS) + (seenTick % 1);
      let flight = this.others.get(bullet.id);
      if (!flight) {
        flight = { path: this.rules.flight(bullet.x, bullet.y, bullet.angle), age: 0, over: false, lead };
        this.others.set(bullet.id, flight);
        const [muzzle = bullet] = flight.path;
        this.effects.push({ kind: "shot", x: muzzle.x, y: muzzle.y, angle: bullet.angle });
      }
      if (flight.over) continue;
      if (bullet.ended > 0) flight.path.length = Math.min(flight.path.length, bullet.ended + 1);
      this.fly(flight, age + flight.lead * Math.min(1, age / CATCH_UP_TICKS), self);
    }
    for (const id of this.others.keys()) if (!present.has(id)) this.others.delete(id);

    const effects = this.effects;
    this.effects = [];
    const bullets = [...draw("own", this.own), ...draw("other", this.others)];
    return { bullets, effects };
  }

  /** Moves a bullet on, up to a rock or the first player it touches. */
  private fly(flight: Flight, to: number, players: Player[]) {
    const last = flight.path.length - 1;
    for (let age = flight.age; ; age = Math.min(age + CHECK_EVERY, to, last)) {
      const at = pointAt(flight.path, age);
      const hit = players.find((p) => Math.hypot(p.x - at.x, p.y - at.y) < PLAYER_RADIUS);
      flight.age = Math.max(flight.age, age);
      if (hit || age >= last) {
        flight.over = true;
        this.effects.push({ kind: hit && !hit.protected ? "hit" : "impact", ...at, angle: angleAt(flight.path, age) });
        return;
      }
      if (age >= to) return;
    }
  }
}

function draw(owner: string, flights: Map<number, Flight>): Bullet[] {
  return [...flights]
    .filter(([, { over }]) => !over)
    .map(([id, { path, age }]) => ({ id: `${owner}${id}`, ...pointAt(path, age), angle: angleAt(path, age) }));
}

function pointAt(path: Point[], age: number): Point {
  const from = path[Math.floor(age)] ?? path.at(-1) ?? { x: 0, y: 0 };
  const to = path[Math.floor(age) + 1] ?? from;
  const t = age % 1;
  return { x: from.x + (to.x - from.x) * t, y: from.y + (to.y - from.y) * t };
}

function angleAt(path: Point[], age: number): number {
  const i = Math.max(0, Math.min(Math.floor(age), path.length - 2));
  const from = path[i];
  const to = path[i + 1];
  return from && to ? Math.atan2(to.y - from.y, to.x - from.x) : 0;
}

function modulo(value: number, by: number) {
  return ((value % by) + by) % by;
}
