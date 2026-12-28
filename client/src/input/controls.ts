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

const SCROLL_PAUSE_MS = 120;

/** Follows keyboard and mouse. The player is at the centre of the screen. */
export function trackControls(surface: HTMLElement): Controls {
  const held = new Map<string, Direction>();
  let aim = 0;
  let shooting = false;
  // Pressed since the last read, even if already released.
  let clicked = false;
  const pressed = new Set<string>();
  let scrolledAt = 0;

  window.addEventListener("keydown", (e) => {
    if (isWriting(e.target) || e.ctrlKey || e.metaKey || e.altKey) return;
    const direction = directions.get(e.code);
    if (direction) held.set(e.code, direction);
    if (direction || e.code === "Space") e.preventDefault(); // neither scrolls nor clicks
    if (!e.repeat) pressed.add(e.code);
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
    if (e.button === 2) pressed.add("Right");
    if (e.button !== 0) return;
    shooting = clicked = true;
  });
  window.addEventListener("pointerup", (e) => {
    if (e.button === 0) shooting = false;
  });
  surface.addEventListener("contextmenu", (e) => e.preventDefault());
  surface.addEventListener(
    "wheel",
    ({ timeStamp }) => {
      // One turn of a wheel or one swipe is many events.
      if (timeStamp - scrolledAt > SCROLL_PAUSE_MS) pressed.add("Wheel");
      scrolledAt = timeStamp;
    },
    { passive: true },
  );

  return {
    get aim() {
      return aim;
    },
    read(slot) {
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
        reload: Number(pressed.has("KeyR")),
        swap: Number(pressed.has("KeyQ") || pressed.has("Wheel") || pressed.has(slot === 0 ? "Digit2" : "Digit1")),
        use: Number(pressed.has("KeyE")),
        power: Number(pressed.has("KeyF") || pressed.has("Right")),
        taunt: Number(pressed.has("KeyT") || pressed.has("Space")),
      };
      clicked = false;
      pressed.clear();
      return input;
    },
  };
}

function isWriting(target: EventTarget | null) {
  return target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement;
}

/** The same controls, for a screen on which the world is turned: up stays up. */
export function turned(controls: Controls, toWorld: (angle: number) => number): Controls {
  return {
    get aim() {
      return toWorld(controls.aim);
    },
    read(slot) {
      const input = controls.read(slot);
      const length = Math.hypot(input.moveX, input.moveY);
      if (length === 0) return { ...input, aim: toWorld(input.aim) };
      const angle = toWorld(Math.atan2(input.moveY, input.moveX));
      // Straight stays exactly straight, as long as the screen is.
      const snap = (value: number) => (Math.abs(value) < 1e-9 ? 0 : value);
      return {
        ...input,
        aim: toWorld(input.aim),
        moveX: snap(Math.cos(angle)),
        moveY: snap(Math.sin(angle)),
      };
    },
  };
}
