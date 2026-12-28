/** What the player does during one tick. */
export type Input = { moveX: number; moveY: number; aim: number };

/** How the server moves players. It sends these numbers in Welcome. */
export type Rules = {
  tickRate: number;
  worldWidth: number;
  worldHeight: number;
  playerSpeed: number;
  playerRadius: number;
};

export type Point = { x: number; y: number };

/** One tick of walking: the same as move in server/internal/game/player.go. */
export function move(from: Point, input: Pick<Input, "moveX" | "moveY">, rules: Rules): Point {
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
