import { expect, test } from "bun:test";
import { Bullets, type Target } from "./bullets";
import { Rules } from "./rules";

const wasm = await Bun.file(new URL("rules.wasm", import.meta.url)).arrayBuffer();

test("players see their own bullets, unless they drew them already", () => {
  const bullets = new Bullets(new Rules(new WebAssembly.Module(wasm), 0), 1);
  const around = {
    ownTick: 12,
    seenTick: 12,
    lead: 0,
    still: false,
    self: { x: 500, y: 500, radius: 40 },
    targets: [],
  };
  const bullet = { x: 500, y: 500, angle: 0, gun: 1, owner: 1, born: 10, ended: 0 };
  const seen = [
    { ...bullet, id: 1, fired: 1 },
    { ...bullet, id: 2, fired: 0 },
  ];
  expect(bullets.frame(seen, around).bullets.map(({ id }) => id)).toEqual(["other2"]);
});

test("a bullet hangs in front of somebody until time goes on", () => {
  const bullets = new Bullets(new Rules(new WebAssembly.Module(wasm), 0), 1);
  const bullet = { id: 1, x: 500, y: 500, angle: 0, gun: 1, owner: 2, fired: 0, ended: 0 };
  const at = (seenTick: number, born: number, still: boolean, targets: Target[] = []) => {
    const around = { ownTick: seenTick, seenTick, lead: 9, still, self: undefined, targets };
    return bullets.frame([{ ...bullet, born }], around).bullets[0]?.x;
  };
  at(10, 10, true);
  // The server holds it when it is five ticks old, and tells so every other tick.
  for (let tick = 15; tick < 40; tick += 0.25) at(tick, Math.floor(tick / 2) * 2 - 5, true);
  const held = at(41.9, 35, true) ?? 0;
  expect(at(41, 35, true)).toBe(held);
  expect(at(42, 43, true)).toBe(held);
  const flown = new Rules(new WebAssembly.Module(wasm), 0).flight(500, 500, 0, 1);
  expect(held).toBeLessThanOrEqual(flown[5]?.x ?? 0);
  expect(held).toBeGreaterThan(flown[3]?.x ?? 0);
  expect(at(44, 37, false)).toBeGreaterThan(held);
});
