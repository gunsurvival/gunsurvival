import { Container, Sprite, type Texture } from "pixi.js";
import type { Circle, Point } from "../game/rules";

const RUSTLE_MS = 450;

/** Bushes hide what is in them, and shake when something moves there. */
export class Bushes {
  readonly root = new Container();
  private readonly bushes: { sprite: Sprite; circle: Circle; turn: number; rustle: number }[];

  constructor(circles: Circle[], texture: Texture) {
    this.bushes = circles.map((circle) => {
      const sprite = new Sprite({ texture, anchor: 0.5, position: { x: circle.x, y: circle.y } });
      sprite.setSize(circle.radius * 2.35); // its spikes reach further than what hides
      const turn = circle.x; // any angle, but the same for everyone
      sprite.rotation = turn;
      this.root.addChild(sprite);
      return { sprite, circle, turn, rustle: 0 };
    });
  }

  rustle({ x, y }: Point) {
    for (const bush of this.bushes) {
      if (Math.hypot(bush.circle.x - x, bush.circle.y - y) < bush.circle.radius + 40) bush.rustle = RUSTLE_MS;
    }
  }

  /** @param self where the player is: they can see through their own bush */
  update(self: Point | undefined, elapsed: number) {
    for (const bush of this.bushes) {
      const { sprite, circle } = bush;
      const inside = self && Math.hypot(circle.x - self.x, circle.y - self.y) < circle.radius + 20;
      const alpha = inside ? 0.5 : 0.97;
      sprite.alpha += (alpha - sprite.alpha) * Math.min(1, elapsed / 90);
      bush.rustle = Math.max(0, bush.rustle - elapsed);
      const strength = bush.rustle / RUSTLE_MS;
      sprite.rotation = bush.turn + Math.sin(bush.rustle / 28) * 0.09 * strength;
    }
  }
}
