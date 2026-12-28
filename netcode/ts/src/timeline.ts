import type { Entity, Field, Kind } from "./field";
import type { Snapshot } from "./snapshot";

// How many recent snapshots decide the delay: three seconds.
const WINDOW = 90;
// Share of them that must be there in time. The rest would cost everyone more delay.
const IN_TIME = 0.97;
// The delay changes by playing this much faster or slower, too little to notice.
const SPEED_CHANGE = 0.1;
// With a larger difference (a hidden tab, a stalled network) playback jumps.
const MAX_DRIFT_MS = 500;

/**
 * Plays snapshots back slightly late, so there are two to blend between even when they
 * arrive unevenly or not at all. It measures how late that must be: little on a
 * good network, more on a bad one.
 */
export class Timeline<Entities extends Record<string, Entity>> {
  private frames: Snapshot<Entities>[] = [];
  private newest: number | undefined;
  /** For recent snapshots, how late playback had to be for them to arrive in time, in ticks. */
  private readonly needed: number[] = [];
  private playhead: { tick: number; at: number } | undefined;

  constructor(
    private readonly tickRate: number,
    private readonly kinds: Kind[],
  ) {}

  /** The tick last shown, with a fraction. 0 before the first snapshot. */
  get tick() {
    return this.playhead?.tick ?? this.newest ?? 0;
  }

  push(frame: Snapshot<Entities>, now: number) {
    if (this.newest !== undefined) {
      if (frame.tick <= this.newest) return; // overtaken by a newer one
      // Playback needs this snapshot as soon as it passes the one before.
      this.needed.push(this.toTicks(now) - this.newest);
      if (this.needed.length > WINDOW) this.needed.shift();
    }
    this.newest = frame.tick;
    this.frames.push(frame);
    // A hidden tab receives snapshots but never samples, so keep a second or two at most.
    if (this.frames.length > this.tickRate) this.frames.shift();
  }

  /** The world to draw, or undefined before the first snapshot. */
  sample(now: number): Snapshot<Entities>["entities"] | undefined {
    const at = this.advance(now);
    if (at === undefined) return undefined;
    let [from, to] = this.frames;
    while (to && to.tick <= at) {
      this.frames.shift();
      [from, to] = this.frames;
    }
    if (!from) return undefined;
    if (!to) return from.entities;

    const t = Math.max(0, (at - from.tick) / (to.tick - from.tick));
    const blended: Record<string, Entity[]> = {};
    for (const { name, fields } of this.kinds) {
      const targets = new Map(to.entities[name]?.map((e) => [e.id, e]));
      blended[name] = (from.entities[name] ?? []).map((e) => {
        const target = targets.get(e.id);
        return target ? blend(fields, e, target, t) : e;
      });
    }
    return blended as Snapshot<Entities>["entities"];
  }

  /** Moves playback on to `now` and returns the tick to show. */
  private advance(now: number): number | undefined {
    if (this.needed.length === 0) return this.newest;
    const sorted = this.needed.toSorted((a, b) => a - b);
    const delay = sorted[Math.floor((sorted.length - 1) * IN_TIME)] ?? 0;
    const target = this.toTicks(now) - delay;

    let tick = target;
    if (this.playhead) {
      const elapsed = this.toTicks(now - this.playhead.at);
      const steady = this.playhead.tick + elapsed;
      const drift = target - steady;
      if (Math.abs(drift) < this.toTicks(MAX_DRIFT_MS)) {
        const most = elapsed * SPEED_CHANGE;
        tick = steady + Math.max(-most, Math.min(drift, most));
      }
    }
    this.playhead = { tick, at: now };
    return tick;
  }

  private toTicks(ms: number) {
    return (ms * this.tickRate) / 1000;
  }
}

function blend(fields: Field[], from: Entity, to: Entity, t: number): Entity {
  const a = from as Record<string, number>;
  const b = to as Record<string, number>;
  const blended: Record<string, number> = { ...a };
  for (const { name, discrete, wraps, min, max } of fields) {
    if (discrete) continue;
    const start = a[name] ?? 0;
    let distance = (b[name] ?? 0) - start;
    // Turn the short way round.
    if (wraps) distance -= Math.round(distance / (max - min)) * (max - min);
    blended[name] = start + distance * t;
  }
  return blended as Entity;
}
