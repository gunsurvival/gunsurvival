import { expect, test } from "bun:test";
// Written by the server's TestMovementMatchesFixture.
import fixture from "../../../server/internal/game/testdata/movement.json";
import { move } from "./move";

const rules = {
  tickRate: fixture.tick_rate,
  worldWidth: fixture.world_width,
  worldHeight: fixture.world_height,
  playerSpeed: fixture.player_speed,
  playerRadius: fixture.player_radius,
};

for (const { name, start, move_x, move_y, path } of fixture.cases) {
  test(`moves like the server: ${name}`, () => {
    let at = start;
    for (const expected of path) {
      at = move(at, { moveX: move_x, moveY: move_y }, rules);
      expect(at.x).toBeCloseTo(expected.x, 9);
      expect(at.y).toBeCloseTo(expected.y, 9);
    }
  });
}
