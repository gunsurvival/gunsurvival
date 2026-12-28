import { type Input, move, type Point, quantize, type Rules } from "./move";

export type NumberedInput = Input & { seq: number };

// After a longer pause (a hidden tab) the missed ticks are dropped. The server
// lets a player catch up on 250 ms.
const MAX_CATCH_UP_MS = 200;

// When the server disagrees, the character slides to the right place: two thirds of the
// way in this time, nearly all of it in three times as long.
const CORRECTION_MS = 40;
// Further than this is not a correction but a new place.
const MAX_SLIDE = 200;

/**
 * Moves the player's own character as soon as a key is pressed. When the server
 * reports where it put the character, the inputs it had not seen yet are replayed
 * from there.
 */
export class Prediction {
  private readonly tickMs: number;
  private unconfirmed: NumberedInput[] = [];
  private seq = 0;
  private previous: Point;
  private current: Point;
  private nextTickAt: number;
  /** What is still to slide, as it was at a moment. */
  private slide = { x: 0, y: 0, at: 0 };

  constructor(
    private readonly rules: Rules,
    start: Point,
    now: number,
  ) {
    this.tickMs = 1000 / rules.tickRate;
    this.previous = this.current = start;
    this.nextTickAt = now;
  }

  /** Plays every tick that is due and returns its inputs, for the server. */
  advance(now: number, read: () => Input): NumberedInput[] {
    this.nextTickAt = Math.max(this.nextTickAt, now - MAX_CATCH_UP_MS);
    const played: NumberedInput[] = [];
    while (this.nextTickAt <= now) {
      this.nextTickAt += this.tickMs;
      this.seq += 1;
      const input = { ...quantize(read()), seq: this.seq };
      this.previous = this.current;
      this.current = move(this.current, input, this.rules);
      played.push(input);
    }
    this.unconfirmed.push(...played);
    return played;
  }

  /** @param inputSeq the last input that the server's position includes */
  reconcile(server: Point, inputSeq: number, now: number) {
    const shown = this.position(now);
    this.unconfirmed = this.unconfirmed.filter((input) => input.seq > inputSeq);
    let replayed: Point = { x: server.x, y: server.y };
    let beforeLast = replayed;
    for (const input of this.unconfirmed) {
      beforeLast = replayed;
      replayed = move(replayed, input, this.rules);
    }
    // With nothing to replay there is no earlier point to blend from, so keep the old one.
    if (this.unconfirmed.length > 0) this.previous = beforeLast;
    this.current = replayed;

    // Keep showing the old position and slide from there.
    const target = this.predicted(now);
    const [x, y] = [shown.x - target.x, shown.y - target.y];
    this.slide = Math.hypot(x, y) > MAX_SLIDE ? { x: 0, y: 0, at: now } : { x, y, at: now };
  }

  /** Where to draw the player. */
  position(now: number): Point {
    const left = Math.exp((this.slide.at - now) / CORRECTION_MS);
    const { x, y } = this.predicted(now);
    return { x: x + this.slide.x * left, y: y + this.slide.y * left };
  }

  /** Between the last two ticks, so it is smooth at any frame rate. */
  private predicted(now: number): Point {
    const t = Math.min(1, Math.max(0, 1 - (this.nextTickAt - now) / this.tickMs));
    return {
      x: this.previous.x + (this.current.x - this.previous.x) * t,
      y: this.previous.y + (this.current.y - this.previous.y) * t,
    };
  }
}
