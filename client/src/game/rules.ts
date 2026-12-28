/** What the player does during one tick. The names are those of the input fields in server/internal/match. */
export type Input = {
  moveX: number;
  moveY: number;
  aim: number;
  shoot: number;
  reload: number;
  swap: number;
  use: number;
  taunt: number;
  power: number;
};

export type Point = { x: number; y: number };
export type Circle = Point & { radius: number };

const UNCOUNTED = 255; // Uncounted in server/internal/rules/gun.go

// The order of the numbers in the shared buffer: server/cmd/rules.
const PREDICTED = [
  "x",
  "y",
  "aim",
  "slot",
  "wait",
  "reloading",
  "shots",
  "protected",
  "boxed",
  "gun0",
  "loaded0",
  "spare0",
  "gun1",
  "loaded1",
  "spare1",
  "pace",
  "size",
  "frozen",
  "pushX",
  "pushY",
  "slideX",
  "slideY",
] as const;
const INPUT = ["moveX", "moveY", "aim", "shoot", "reload", "swap"] as const;
const INPUT_AT = PREDICTED.length;
const ANGLES_AT = INPUT_AT + 8;
const BUFFER_SIZE = 1024;

/** The part of the player that their own inputs change. Flags are 0 or 1, times are in ticks. */
export type Predicted = { [Name in (typeof PREDICTED)[number]]: number };

/** A place on a bullet's way. */
export type FlightPoint = Point & { bounced: boolean };

export const PLAYER_RADIUS = 40;
export const CRATE_RADIUS = 42;
export const MAX_HEALTH = 100;
export const TICKS_PER_SECOND = 60;

type Exports = {
  memory: WebAssembly.Memory;
  _initialize(): void;
  buffer(): number;
  load(seed: number): void;
  tune(count: number): void;
  setCrates(count: number): void;
  step(): number;
  flight(x: number, y: number, angle: number, gun: number): number;
  magazine(gun: number): number;
  reload(gun: number): number;
  bulletSize(gun: number): number;
  endless(gun: number): number;
};

/**
 * The server's own rules (server/internal/rules), compiled to WebAssembly: walking around
 * rocks, guns and the flight of bullets. They decide what to show until the server answers.
 */
export class Rules {
  readonly mapSize: number;
  readonly rocks: Circle[];
  readonly bushes: Circle[];
  private readonly wasm: Exports;

  constructor(module: WebAssembly.Module, mapSeed: number) {
    this.wasm = new WebAssembly.Instance(module).exports as Exports;
    this.wasm._initialize();
    this.wasm.load(mapSeed);
    const numbers = this.buffer();
    const [size = 0, rocks = 0, bushes = 0] = numbers;
    const circles = Array.from({ length: rocks + bushes }, (_, i) => {
      const [x = 0, y = 0, radius = 0] = numbers.subarray(3 + 3 * i);
      return { x, y, radius };
    });
    this.mapSize = size;
    this.rocks = circles.slice(0, rocks);
    this.bushes = circles.slice(rocks);
  }

  /** Laws change the numbers. What they mean, only the rules know. */
  tune(tuning: number[]) {
    this.buffer().set(tuning.slice(0, BUFFER_SIZE));
    this.wasm.tune(tuning.length);
  }

  /** Crates are in the way too, and only the server knows where they stand now. */
  setCrates(crates: Point[]) {
    const numbers = this.buffer();
    crates.forEach(({ x, y }, i) => {
      numbers[2 * i] = x;
      numbers[2 * i + 1] = y;
    });
    this.wasm.setCrates(crates.length);
  }

  /** Plays one tick of input. Returns the angle of every bullet that was fired in it. */
  step<P extends Predicted>(player: P, input: Input): { player: P; fired: number[] } {
    const numbers = this.buffer();
    PREDICTED.forEach((name, i) => {
      numbers[i] = player[name];
    });
    INPUT.forEach((name, i) => {
      numbers[INPUT_AT + i] = input[name];
    });
    const fired = this.wasm.step();
    const after: P = { ...player };
    PREDICTED.forEach((name, i) => {
      Object.assign(after, { [name]: numbers[i] ?? 0 });
    });
    return { player: after, fired: [...numbers.subarray(ANGLES_AT, ANGLES_AT + fired)] };
  }

  /** Where a bullet fired from x, y is after every tick, until it hits a rock or falls. */
  flight(x: number, y: number, angle: number, gun: number): FlightPoint[] {
    const count = this.wasm.flight(x, y, angle, gun);
    const numbers = this.buffer();
    return Array.from({ length: count }, (_, i) => {
      const [px = 0, py = 0, bounced = 0] = numbers.subarray(3 * i);
      return { x: px, y: py, bounced: bounced !== 0 };
    });
  }

  /** Whether a gun is none, such as the sword of some law: it has no rounds to count. */
  isCounted(gun: number): boolean {
    return this.wasm.magazine(gun) < UNCOUNTED;
  }

  /** How many ticks a gun takes to reload. */
  reloadTicks(gun: number): number {
    return this.wasm.reload(gun);
  }

  /** The radius of what a gun shoots. */
  bulletSize(gun: number): number {
    return this.wasm.bulletSize(gun);
  }

  /** Whether a gun never runs out of rounds. */
  isEndless(gun: number): boolean {
    return this.wasm.endless(gun) !== 0;
  }

  /** A new view each time: the old one breaks when the memory grows. */
  private buffer() {
    return new Float64Array(this.wasm.memory.buffer, this.wasm.buffer(), BUFFER_SIZE);
  }
}
