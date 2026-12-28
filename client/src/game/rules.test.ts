import { expect, test } from "bun:test";
import { join } from "node:path";
// Written by the server's TestRulesMatchFixture.
import fixture from "../../../server/internal/rules/testdata/rules.json";
import { type Predicted, Rules } from "./rules";

const module = new WebAssembly.Module(await Bun.file(join(import.meta.dir, "rules.wasm")).bytes());
const rules = new Rules(module, fixture.seed);

const start: Predicted = {
  ...{ x: fixture.start[0] ?? 0, y: fixture.start[1] ?? 0, aim: 0, slot: 0, wait: 0, reloading: 0, shots: 0 },
  ...{ protected: 1, boxed: 0, gun0: 1, loaded0: 6, spare0: 0, gun1: 3, loaded1: 2, spare1: 4, fast: 0, frozen: 0 },
};
const idle = { moveX: 0, moveY: 0, aim: 0, shoot: 0, reload: 0, swap: 0, use: 0, taunt: 0, power: 0 };

function expectClose(got: number[], want: number[]) {
  expect(got.length).toBe(want.length);
  got.forEach((value, i) => {
    expect(value).toBeCloseTo(want[i] ?? Number.NaN, 6);
  });
}

// If one of these fails, rules.wasm is probably older than server/internal/rules: run make rules.
test("makes the server's map", () => {
  expect(rules.rocks.length).toBe(fixture.rocks.length);
  rules.rocks.forEach(({ x, y, radius }, i) => {
    expectClose([x, y, radius], fixture.rocks[i] ?? []);
  });
  expect(rules.bushes.length).toBeGreaterThan(0);
});

test("walks and shoots like the server", () => {
  rules.setCrates(fixture.crates.map(([x = 0, y = 0]) => ({ x, y })));
  let player = start;
  const angles: number[] = [];
  fixture.play.forEach(({ ticks, move_x: moveX, move_y: moveY, aim, shoot, reload, swap, fast, frozen }, i) => {
    const input = { ...idle, moveX, moveY, aim, shoot: Number(shoot), reload: Number(reload), swap: Number(swap) };
    player = { ...player, fast: Number(fast), frozen: Number(frozen) };
    for (let tick = 0; tick < ticks; tick++) {
      const after = rules.step(player, input);
      player = after.player;
      angles.push(...after.fired);
    }
    expectClose(Object.values(player), fixture.players[i] ?? []);
  });
  expectClose(angles, fixture.angles);
  rules.setCrates([]);
});

test("bullets fly like the server's", () => {
  for (const { x, y, angle, gun, path } of fixture.flights) {
    const got = rules.flight(x, y, angle, gun);
    expectClose(
      got.flatMap((at) => [at.x, at.y, Number(at.bounced)]),
      path.flat(),
    );
  }
});

test("the WebAssembly memory does not grow with every step", () => {
  let player = start;
  const { memory } = Reflect.get(rules, "wasm") as { memory: WebAssembly.Memory };
  const before = memory.buffer.byteLength;
  for (let i = 0; i < 200_000; i++) {
    player = rules.step(player, { ...idle, moveX: 1, moveY: 0.2, shoot: 1 }).player;
    if (i % 100 === 0) rules.flight(start.x, start.y, i, 1);
  }
  expect(memory.buffer.byteLength).toBe(before);
});
