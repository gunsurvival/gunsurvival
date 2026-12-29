import { expect, test } from "bun:test";
import { Bullets } from "./bullets";
import { Rules } from "./rules";

const wasm = await Bun.file(new URL("rules.wasm", import.meta.url)).arrayBuffer();

test("players see their own bullets, unless they drew them already", () => {
  const bullets = new Bullets(new Rules(new WebAssembly.Module(wasm), 0), 1);
  const around = { ownTick: 12, seenTick: 12, lead: 0, self: { x: 500, y: 500, radius: 40 }, targets: [] };
  const bullet = { x: 500, y: 500, angle: 0, gun: 1, owner: 1, born: 10, ended: 0 };
  const seen = [
    { ...bullet, id: 1, fired: 1 },
    { ...bullet, id: 2, fired: 0 },
  ];
  expect(bullets.frame(seen, around).bullets.map(({ id }) => id)).toEqual(["other2"]);
});
