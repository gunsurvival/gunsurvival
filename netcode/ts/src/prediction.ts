import type { Numbered } from "./input";

// After a longer pause (a hidden tab) the missed ticks are dropped. The server
// lets a player catch up on 250 ms.
const MAX_CATCH_UP_MS = 200;

// When the server disagrees, the character slides to the right place: two thirds of the
// way in this time, nearly all of it in three times as long.
const CORRECTION_MS = 40;

type NumericKeys<State> = { [Key in keyof State]: State[Key] extends number ? Key : never }[keyof State];

export type PredictionOptions<State, Input> = {
  tickRate: number;
  /** What one tick of input does to the player. Must do exactly what the server's Apply does. */
  step(state: State, input: Input): State;
  /** Rounds an input to what the server will receive. */
  round(input: Input): Input;
  /** The parts of the state that move smoothly, such as x and y. The rest jumps. */
  smooth: NumericKeys<State>[];
  /** A correction longer than this is not a mistake but a new place, so it jumps. */
  maxSlide: number;
};

/**
 * Moves the player's own character as soon as a key is pressed. When the server
 * reports where it put the character, the inputs it had not seen yet are replayed
 * from there.
 */
export class Prediction<State, Input> {
  private readonly tickMs: number;
  private unconfirmed: Numbered<Input>[] = [];
  private seq = 0;
  private previous: State;
  private current: State;
  private nextTickAt: number;
  /** What was still to slide at a moment, by smooth key. */
  private slide: { distances: number[]; at: number };

  constructor(
    private readonly options: PredictionOptions<State, Input>,
    start: State,
    now: number,
  ) {
    this.tickMs = 1000 / options.tickRate;
    this.previous = this.current = start;
    this.nextTickAt = now;
    this.slide = { distances: options.smooth.map(() => 0), at: now };
  }

  /**
   * Plays every tick that is due and returns its inputs, for the server.
   *
   * @param onTick sees each tick once, when it is first played, never when it is replayed
   */
  advance(now: number, read: () => Input, onTick?: (seq: number, state: State) => void): Numbered<Input>[] {
    this.nextTickAt = Math.max(this.nextTickAt, now - MAX_CATCH_UP_MS);
    const played: Numbered<Input>[] = [];
    while (this.nextTickAt <= now) {
      this.nextTickAt += this.tickMs;
      this.seq += 1;
      const input = this.options.round(read());
      this.previous = this.current;
      this.current = this.options.step(this.current, input);
      played.push({ seq: this.seq, input });
      onTick?.(this.seq, this.current);
    }
    this.unconfirmed.push(...played);
    return played;
  }

  /**
   * @param inputSeq the last input that the server's state includes
   * @param moved whether the character is somewhere new on purpose, so that nothing slides
   */
  reconcile(server: State, inputSeq: number, now: number, moved = false) {
    const shown = this.state(now);
    this.unconfirmed = this.unconfirmed.filter(({ seq }) => seq > inputSeq);
    let replayed = server;
    let beforeLast = server;
    for (const { input } of this.unconfirmed) {
      beforeLast = replayed;
      replayed = this.options.step(replayed, input);
    }
    // With nothing to replay there is no earlier state to blend from, so keep the old one.
    if (this.unconfirmed.length > 0) this.previous = beforeLast;
    this.current = replayed;

    // Keep showing the old place and slide from there.
    const target = this.predicted(now);
    const distances = this.options.smooth.map((key) => Number(shown[key]) - Number(target[key]));
    const jump = moved || Math.hypot(...distances) > this.options.maxSlide;
    this.slide = { distances: jump ? distances.map(() => 0) : distances, at: now };
    if (jump) this.previous = this.current;
  }

  /** The last tick played, with the part of the next one that has passed. */
  tick(now: number): number {
    return this.seq + this.passed(now);
  }

  /** What to draw. */
  state(now: number): State {
    const left = Math.exp((this.slide.at - now) / CORRECTION_MS);
    const state = this.predicted(now);
    return this.withSmooth(state, (key, i) => Number(state[key]) + (this.slide.distances[i] ?? 0) * left);
  }

  /** Between the last two ticks, so it is smooth at any frame rate. */
  private predicted(now: number): State {
    const t = this.passed(now);
    const { previous, current } = this;
    return this.withSmooth(
      current,
      (key) => Number(previous[key]) + (Number(current[key]) - Number(previous[key])) * t,
    );
  }

  private passed(now: number) {
    return Math.min(1, Math.max(0, 1 - (this.nextTickAt - now) / this.tickMs));
  }

  private withSmooth(state: State, value: (key: NumericKeys<State>, index: number) => number): State {
    const changed = { ...state };
    this.options.smooth.forEach((key, i) => {
      changed[key] = value(key, i) as State[NumericKeys<State>];
    });
    return changed;
  }
}
