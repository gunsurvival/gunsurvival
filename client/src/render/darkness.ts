import { Container, Sprite, Texture } from "pixi.js";
import type { Point } from "../game/rules";

/** How far one sees at night: DarkSight in server/internal/game, which sends no more. */
export const DARK_SIGHT = 380;
const FADE_MS = 500;
const RADIUS = 1024; // of the picture below

/** Night, with a lamp around the player. Muzzle flashes are drawn above it. */
export class Darkness {
  readonly root = new Container({ visible: false, alpha: 0 });

  constructor() {
    const lamp = new Sprite({ texture: lampTexture(), anchor: 0.5 });
    lamp.scale.set(2);
    this.root.addChild(lamp);
  }

  update(dark: boolean, { x, y }: Point, elapsed: number) {
    this.root.alpha = Math.max(0, Math.min(1, this.root.alpha + (dark ? elapsed : -elapsed) / FADE_MS));
    this.root.visible = this.root.alpha > 0;
    this.root.position.set(x, y);
  }
}

function lampTexture(): Texture {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = RADIUS;
  const context = canvas.getContext("2d");
  if (!context) return Texture.EMPTY;
  const middle = RADIUS / 2;
  // The picture is drawn at twice its size.
  const light = context.createRadialGradient(middle, middle, 40, middle, middle, DARK_SIGHT / 2);
  light.addColorStop(0, "rgb(5 10 16 / 0)");
  light.addColorStop(0.6, "rgb(5 10 16 / 45%)");
  light.addColorStop(1, "rgb(5 10 16 / 97%)");
  context.fillStyle = light;
  context.fillRect(0, 0, RADIUS, RADIUS);
  return Texture.from(canvas);
}
