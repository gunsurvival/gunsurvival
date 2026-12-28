export type Pose = { id: number; x: number; y: number; aim: number };
type Frame = { tick: number; players: Pose[] };

// Two snapshots: the server sends one every other tick.
const DELAY_TICKS = 4;

/**
 * Plays snapshots back a few ticks late, so there are normally two to blend
 * between even when packets arrive unevenly.
 */
export class Timeline {
  private frames: Frame[] = [];
  /** Server tick minus local time in ticks, smoothed over network jitter. */
  private offset: number | undefined;

  constructor(private readonly tickRate: number) {}

  push(frame: Frame, now: number) {
    const sample = frame.tick - this.toTicks(now);
    this.offset = this.offset === undefined ? sample : this.offset + (sample - this.offset) * 0.1;
    this.frames.push(frame);
    // A hidden tab receives snapshots but never samples, so keep two seconds at most.
    if (this.frames.length > this.tickRate) this.frames.shift();
  }

  sample(now: number): Pose[] {
    if (this.offset === undefined) return [];
    const at = this.toTicks(now) + this.offset - DELAY_TICKS;
    let [from, to] = this.frames;
    while (to && to.tick <= at) {
      this.frames.shift();
      [from, to] = this.frames;
    }
    if (!from) return [];
    if (!to) return from.players;

    const t = Math.max(0, (at - from.tick) / (to.tick - from.tick));
    const targets = new Map(to.players.map((p) => [p.id, p]));
    return from.players.map((p) => {
      const target = targets.get(p.id);
      return target ? blend(p, target, t) : p;
    });
  }

  private toTicks(ms: number) {
    return (ms * this.tickRate) / 1000;
  }
}

function blend(a: Pose, b: Pose, t: number): Pose {
  // Turn the short way round when the angle crosses ±π.
  const turn = Math.atan2(Math.sin(b.aim - a.aim), Math.cos(b.aim - a.aim));
  return {
    id: a.id,
    x: a.x + (b.x - a.x) * t,
    y: a.y + (b.y - a.y) * t,
    aim: a.aim + turn * t,
  };
}
