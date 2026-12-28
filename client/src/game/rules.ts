/** What the player does during one tick. The names are those of the input fields in server/internal/match. */
export type Input = { moveX: number; moveY: number; aim: number; shoot: number; reload: number };

/** A player as the server sends them. Flags are 0 or 1. */
export type Player = {
  id: number;
  x: number;
  y: number;
  aim: number;
  /** 0 is dead. */
  health: number;
  ammo: number;
  /** Ticks that the gun is still busy. */
  wait: number;
  reloading: number;
  protected: number;
};

export type Point = { x: number; y: number };
export type Rock = Point & { radius: number };

export const PLAYER_RADIUS = 40;
export const MAX_HEALTH = 100;

// The order of the numbers in the shared buffer: server/cmd/rules.
const PLAYER = ["x", "y", "aim", "health", "ammo", "wait", "reloading", "protected"] as const;
const INPUT = ["moveX", "moveY", "aim", "shoot", "reload"] as const;
const BUFFER_SIZE = 1024;

type Exports = {
  memory: WebAssembly.Memory;
  _initialize(): void;
  buffer(): number;
  load(seed: number): number;
  step(): number;
  flight(x: number, y: number, angle: number): number;
};

/**
 * The server's own rules (server/internal/rules), compiled to WebAssembly: walking around
 * rocks, guns and the flight of bullets. They decide what to show until the server answers.
 */
export class Rules {
  readonly mapSize: number;
  readonly rocks: Rock[];
  private readonly wasm: Exports;

  constructor(module: WebAssembly.Module, mapSeed: number) {
    this.wasm = new WebAssembly.Instance(module).exports as Exports;
    this.wasm._initialize();
    const count = this.wasm.load(mapSeed);
    const numbers = this.buffer();
    this.mapSize = numbers[0] ?? 0;
    this.rocks = Array.from({ length: count }, (_, i) => {
      const [x = 0, y = 0, radius = 0] = numbers.subarray(1 + 3 * i);
      return { x, y, radius };
    });
  }

  /** Plays one tick of input. */
  step(player: Player, input: Input): { player: Player; fired: boolean } {
    const numbers = this.buffer();
    PLAYER.forEach((name, i) => {
      numbers[i] = player[name];
    });
    INPUT.forEach((name, i) => {
      numbers[PLAYER.length + i] = input[name];
    });
    const fired = this.wasm.step() !== 0;
    const after = { ...player };
    PLAYER.forEach((name, i) => {
      after[name] = numbers[i] ?? 0;
    });
    return { player: after, fired };
  }

  /** Where a bullet fired from x, y is after every tick, until it hits a rock or falls. */
  flight(x: number, y: number, angle: number): Point[] {
    const count = this.wasm.flight(x, y, angle);
    const numbers = this.buffer();
    return Array.from({ length: count }, (_, i) => ({ x: numbers[2 * i] ?? 0, y: numbers[2 * i + 1] ?? 0 }));
  }

  /** A new view each time: the old one breaks when the memory grows. */
  private buffer() {
    return new Float64Array(this.wasm.memory.buffer, this.wasm.buffer(), BUFFER_SIZE);
  }
}
