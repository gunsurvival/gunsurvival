import type { BulletRecord } from "./entities";
import type { Circle, FlightPoint, Point, Rules } from "./rules";

/** A bullet to draw. */
export type Bullet = Point & { id: string; angle: number; gun: number };

/** Something that bullets did in this frame, for flashes and sounds. */
export type Effect = Point & { kind: "shot" | "impact" | "hit"; angle: number; gun: number; own: boolean };

/** Something that stops bullets. Those without `flesh` only spark. */
export type Target = Circle & { flesh: boolean };

const BORN_WRAPS = 256; // bornWraps in server/internal/match
const SNAPSHOT_EVERY = 2; // snapshotEvery there, in ticks
// Bullets of others catch up with the present over this many ticks.
const CATCH_UP_TICKS = 12;
// The server goes back this far to where a target was on screen (maxBehind in
// server/internal/game), give or take a tick or two. On a slower connection a hit on screen may
// not be one, so then only the server tells.
export const COMPENSATED_TICKS = 9 + 2;
// How finely a flight is checked for things in the way, in ticks.
const CHECK_EVERY = 0.25;

type Flight = { path: FlightPoint[]; age: number; over: boolean; gun: number; own: boolean };

/** What bullets need to know about the world on screen. */
export type Surroundings = {
  /** The player's own tick on screen. */
  ownTick: number;
  /** The tick of the world on screen. */
  seenTick: number;
  /** How many ticks the player is ahead of that world. */
  lead: number;
  /** Time stands still, and bullets hang in the air. */
  still: boolean;
  /** The player, if alive. */
  self: Circle | undefined;
  /** Everything else that stops bullets, as on screen. */
  targets: Target[];
};

/**
 * Draws every bullet from its first tick alone, by the same rules as the server.
 *
 * The player's own bullets fly from the moment of the click, through the world on screen.
 * Those of others appear where their shooter is on screen, slightly in the past, but have
 * to be in the present when they reach the player, who is there. So they fly a
 * little faster at first.
 */
export class Bullets {
  private readonly own = new Map<number, Flight & { fired: number }>();
  private readonly others = new Map<number, Flight & { lead: number }>();
  private effects: Effect[] = [];
  private lastId = 0;

  constructor(
    private readonly rules: Rules,
    private readonly selfId: number,
  ) {}

  /** @param tick the player's own tick in which they were fired */
  fire(tick: number, from: Point, angles: number[], gun: number) {
    for (const angle of angles) {
      const path = this.rules.flight(from.x, from.y, angle, gun);
      this.own.set(this.lastId++, { path, age: 0, over: false, gun, own: true, fired: tick });
    }
    this.flash(from, angles[0] ?? 0, gun, true);
  }

  forgetOwn() {
    this.own.clear();
  }

  /** @param seen the bullets of the world on screen */
  frame(seen: BulletRecord[], { ownTick, seenTick, lead, still, self, targets }: Surroundings) {
    const inTheWay = targets.filter((t) => !t.flesh || lead <= COMPENSATED_TICKS);
    const me = self ? [{ ...self, flesh: true }] : [];
    for (const [id, flight] of this.own) {
      // A rock can send a bullet back to its owner.
      this.fly(flight, ownTick - flight.fired, inTheWay, me);
      if (flight.over) this.own.delete(id);
    }

    const present = new Set<number>();
    const shooters = new Set<string>();
    for (const bullet of seen) {
      const own = bullet.owner === this.selfId;
      if (own && bullet.fired) continue;
      present.add(bullet.id);
      const whole = modulo(Math.floor(seenTick) - bullet.born, BORN_WRAPS);
      // One that hangs in the air is born anew each tick, maybe just after the one on screen.
      const age = whole > BORN_WRAPS - 8 ? 0 : whole + (seenTick % 1);
      let flight = this.others.get(bullet.id);
      if (!flight) {
        const { x, y, angle, gun } = bullet;
        flight = { path: this.rules.flight(x, y, angle, gun), age: 0, over: false, lead: still ? 0 : lead, gun, own };
        this.others.set(bullet.id, flight);
        // All pellets of a shot make one flash and one bang.
        const shot = `${bullet.owner} ${bullet.born} ${x} ${y}`;
        if (!shooters.has(shot) && age < CATCH_UP_TICKS) this.flash(bullet, angle, gun, own);
        shooters.add(shot);
      }
      if (flight.over) continue;
      if (bullet.ended > 0) flight.path.length = Math.min(flight.path.length, bullet.ended + 1);
      // Where one hangs is only known as of the last snapshot. One step further may be into somebody.
      const caughtUp = still ? age - SNAPSHOT_EVERY : age + flight.lead * Math.min(1, age / CATCH_UP_TICKS);
      this.fly(flight, caughtUp, own ? [] : me, own ? me : []);
    }
    for (const id of this.others.keys()) if (!present.has(id)) this.others.delete(id);

    const effects = this.effects;
    this.effects = [];
    return { bullets: [...draw("own", this.own), ...draw("other", this.others)], effects };
  }

  private flash(from: Point, angle: number, gun: number, own: boolean) {
    const [muzzle = from] = this.rules.flight(from.x, from.y, angle, gun);
    this.effects.push({ kind: "shot", x: muzzle.x, y: muzzle.y, angle, gun, own });
  }

  /**
   * Moves a bullet on, up to a rock or the first thing it touches.
   *
   * @param afterBounce what it can hit only after a rock
   */
  private fly(flight: Flight, to: number, targets: Target[], afterBounce: Target[]) {
    // It hangs in the air while time stands still, and touches nobody.
    if (to <= flight.age) return;
    const { path, gun, own } = flight;
    const last = path.length - 1;
    const size = this.rules.bulletSize(gun);
    for (let age = flight.age; ; age = Math.min(age + CHECK_EVERY, to, last)) {
      const at = pointAt(path, age);
      const reachable = path[Math.floor(age)]?.bounced ? [...targets, ...afterBounce] : targets;
      const hit = reachable.find((t) => Math.hypot(t.x - at.x, t.y - at.y) < t.radius + size);
      flight.age = Math.max(flight.age, age);
      if (hit || age >= last) {
        flight.over = true;
        this.effects.push({ kind: hit?.flesh ? "hit" : "impact", ...at, angle: angleAt(path, age), gun, own });
        return;
      }
      if (age >= to) return;
    }
  }
}

function draw(owner: string, flights: Map<number, Flight>): Bullet[] {
  return [...flights]
    .filter(([, { over }]) => !over)
    .map(([id, { path, age, gun }]) => ({
      id: `${owner}${id}`,
      ...pointAt(path, age),
      angle: angleAt(path, age),
      gun,
    }));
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
