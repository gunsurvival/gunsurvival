import type { Controls } from "../game/match";

type Direction = readonly [x: number, y: number];

// Physical key positions, so WASD works on every keyboard layout.
const directions = new Map<string, Direction>([
  ["KeyW", [0, -1]],
  ["ArrowUp", [0, -1]],
  ["KeyS", [0, 1]],
  ["ArrowDown", [0, 1]],
  ["KeyA", [-1, 0]],
  ["ArrowLeft", [-1, 0]],
  ["KeyD", [1, 0]],
  ["ArrowRight", [1, 0]],
]);

/** Follows keyboard and mouse. The player is at the centre of the screen. */
export function trackControls(surface: HTMLElement): Controls {
  const held = new Map<string, Direction>();
  let aim = 0;
  let shooting = false;
  // Pressed since the last read, even if already released.
  let clicked = false;
  let reload = false;

  window.addEventListener("keydown", (e) => {
    const direction = directions.get(e.code);
    if (direction) held.set(e.code, direction);
    if (e.code === "KeyR") reload = true;
  });
  window.addEventListener("keyup", (e) => held.delete(e.code));
  // Nothing is released any more once the window has lost focus.
  window.addEventListener("blur", () => {
    held.clear();
    shooting = false;
  });
  const point = (e: PointerEvent) => {
    aim = Math.atan2(e.clientY - innerHeight / 2, e.clientX - innerWidth / 2);
  };
  window.addEventListener("pointermove", point);
  surface.addEventListener("pointerdown", (e) => {
    point(e);
    if (e.button !== 0) return;
    shooting = clicked = true;
  });
  window.addEventListener("pointerup", (e) => {
    if (e.button === 0) shooting = false;
  });
  surface.addEventListener("contextmenu", (e) => e.preventDefault());

  return {
    get aim() {
      return aim;
    },
    read() {
      let x = 0;
      let y = 0;
      for (const [dx, dy] of held.values()) {
        x += dx;
        y += dy;
      }
      const input = {
        moveX: Math.sign(x),
        moveY: Math.sign(y),
        aim,
        shoot: Number(shooting || clicked),
        reload: Number(reload),
      };
      clicked = reload = false;
      return input;
    },
  };
}
