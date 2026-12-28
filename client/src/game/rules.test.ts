import { expect, test } from "bun:test";
import { join } from "node:path";
// Written by the server's TestRulesMatchFixture.
import fixture from "../../../server/internal/rules/testdata/rules.json";
import { type Player, Rules } from "./rules";

const module = new WebAssembly.Module(await Bun.file(join(import.meta.dir, "rules.wasm")).bytes());
const rules = new Rules(module, fixture.seed);

// If one of these fails, rules.wasm is probably older than server/internal/rules: run make rules.
test("makes the server's map", () => {
  expect(rules.rocks.length).toBe(fixture.rocks.length);
  rules.rocks.forEach(({ x, y, radius }, i) => {
    const [rockX = 0, rockY = 0, rockRadius = 0] = fixture.rocks[i] ?? [];
    expect(x).toBeCloseTo(rockX, 6);
    expect(y).toBeCloseTo(rockY, 6);
    expect(radius).toBeCloseTo(rockRadius, 6);
  });
});

test("walks and shoots like the server", () => {
  const [x = 0, y = 0] = fixture.start;
  let player: Player = { id: 1, x, y, aim: 0, health: 100, ammo: 6, wait: 0, reloading: 0, protected: 1 };
  let shots = 0;
  fixture.play.forEach(({ ticks, move_x: moveX, move_y: moveY, aim, shoot, reload }, i) => {
    for (let tick = 0; tick < ticks; tick++) {
      const after = rules.step(player, { moveX, moveY, aim, shoot: Number(shoot), reload: Number(reload) });
      player = after.player;
      if (after.fired) shots++;
    }
    const got = [player.x, player.y, player.health, player.ammo, player.wait, player.reloading, player.protected];
    fixture.players[i]?.forEach((want, field) => {
      expect(got[field]).toBeCloseTo(want, 6);
    });
    expect(shots).toBe(fixture.shots[i] ?? -1);
  });
});

test("bullets fly like the server's", () => {
  for (const { x, y, angle, path } of fixture.flights) {
    const got = rules.flight(x, y, angle);
    expect(got.length).toBe(path.length);
    got.forEach((at, i) => {
      expect(at.x).toBeCloseTo(path[i]?.[0] ?? Number.NaN, 6);
      expect(at.y).toBeCloseTo(path[i]?.[1] ?? Number.NaN, 6);
    });
  }
});

test("the WebAssembly memory does not grow with every step", () => {
  const [x = 0, y = 0] = fixture.start;
  let player: Player = { id: 1, x, y, aim: 0, health: 100, ammo: 6, wait: 0, reloading: 0, protected: 1 };
  const { memory } = Reflect.get(rules, "wasm") as { memory: WebAssembly.Memory };
  const before = memory.buffer.byteLength;
  for (let i = 0; i < 200_000; i++) {
    player = rules.step(player, { moveX: 1, moveY: 0.2, aim: 0, shoot: 1, reload: 0 }).player;
    if (i % 100 === 0) rules.flight(x, y, i);
  }
  expect(memory.buffer.byteLength).toBe(before);
});
