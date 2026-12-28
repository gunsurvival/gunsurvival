import type { Input } from "./net";

/** How the server moves players. It sends these numbers in Welcome. */
export type Rules = {
  tickRate: number;
  worldWidth: number;
  worldHeight: number;
  playerSpeed: number;
  playerRadius: number;
};
type Point = { x: number; y: number };
export type NumberedInput = Input & { seq: number };

// After a longer pause (a hidden tab) the missed ticks are dropped. The server
// lets a player catch up on 250 ms.
const MAX_CATCH_UP_MS = 200;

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
      const input = { ...read(), seq: this.seq };
      this.previous = this.current;
      this.current = move(this.current, input, this.rules);
      played.push(input);
    }
    this.unconfirmed.push(...played);
    return played;
  }

  reconcile(server: Point & { inputSeq: number }) {
    this.unconfirmed = this.unconfirmed.filter((input) => input.seq > server.inputSeq);
    let replayed: Point = { x: server.x, y: server.y };
    let beforeLast = replayed;
    for (const input of this.unconfirmed) {
      beforeLast = replayed;
      replayed = move(replayed, input, this.rules);
    }
    // With nothing to replay there is no earlier point to blend from, so keep the old one.
    if (this.unconfirmed.length > 0) this.previous = beforeLast;
    this.current = replayed;
  }

  /** Where to draw the player: between the last two ticks, so it is smooth at any frame rate. */
  position(now: number): Point {
    const t = Math.min(1, Math.max(0, 1 - (this.nextTickAt - now) / this.tickMs));
    return {
      x: this.previous.x + (this.current.x - this.previous.x) * t,
      y: this.previous.y + (this.current.y - this.previous.y) * t,
    };
  }
}

/** Must do exactly what World.ApplyInput does in server/internal/game. */
function move(from: Point, input: Input, rules: Rules): Point {
  const distance = rules.playerSpeed / rules.tickRate;
  const length = Math.max(1, Math.hypot(input.moveX, input.moveY));
  const { playerRadius: r } = rules;
  return {
    x: clamp(from.x + (input.moveX / length) * distance, r, rules.worldWidth - r),
    y: clamp(from.y + (input.moveY / length) * distance, r, rules.worldHeight - r),
  };
}

function clamp(value: number, min: number, max: number) {
  return Math.max(min, Math.min(value, max));
}
