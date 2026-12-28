import type { Input } from "./net";

// Physical key positions, so WASD works on every keyboard layout.
const directions: Record<string, [number, number]> = {
  KeyW: [0, -1],
  ArrowUp: [0, -1],
  KeyS: [0, 1],
  ArrowDown: [0, 1],
  KeyA: [-1, 0],
  ArrowLeft: [-1, 0],
  KeyD: [1, 0],
  ArrowRight: [1, 0],
};

/** Returns a function that reads the current input. The player is at the screen centre. */
export function trackControls(): () => Input {
  const held = new Set<string>();
  let aim = 0;
  window.addEventListener("keydown", (e) => {
    if (e.code in directions) held.add(e.code);
  });
  window.addEventListener("keyup", (e) => held.delete(e.code));
  // The keyup is never delivered if the window loses focus first.
  window.addEventListener("blur", () => held.clear());
  window.addEventListener("pointermove", (e) => {
    aim = Math.atan2(e.clientY - innerHeight / 2, e.clientX - innerWidth / 2);
  });

  return () => {
    let x = 0;
    let y = 0;
    for (const code of held) {
      const [dx, dy] = directions[code]!;
      x += dx;
      y += dy;
    }
    return { moveX: Math.sign(x), moveY: Math.sign(y), aim };
  };
}
