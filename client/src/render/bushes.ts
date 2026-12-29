import { Container, type Texture } from "pixi.js";
import type { Circle, Point } from "../game/rules";
import { LookSprite } from "./look-sprite";

const RUSTLE_MS = 450;
// The wind, which is much weaker than somebody who sneaks.
const SWAY = 0.018;
const SWAY_MS = 900;

/** Bushes hide what is in them, and shake when something moves there. */
export class Bushes {
  readonly root = new Container();
  private time = 0;
  private readonly bushes: { sprite: LookSprite; circle: Circle; turn: number; rustle: number }[];

  constructor(
    circles: Circle[],
    private readonly texture: Texture,
  ) {
    this.bushes = circles.map((circle) => {
      const sprite = new LookSprite();
      sprite.position.set(circle.x, circle.y);
      const turn = circle.x; // any angle, but the same for everyone
      sprite.rotation = turn;
      this.root.addChild(sprite);
      return { sprite, circle, turn, rustle: 0 };
    });
  }

  /** @param look what a law made of all of them, or "" */
  dress(look: string) {
    for (const bush of this.bushes) {
      bush.sprite.dress(look, bush.circle.radius * 2.35, this.texture); // its spikes reach further than what hides
      bush.turn = look === "" ? bush.circle.x : 0;
    }
  }

  rustle({ x, y }: Point) {
    for (const bush of this.bushes) {
      if (Math.hypot(bush.circle.x - x, bush.circle.y - y) < bush.circle.radius + 40) bush.rustle = RUSTLE_MS;
    }
  }

  /** @param self where the player is: they can see through their own bush */
  update(self: Point | undefined, elapsed: number) {
    this.time += elapsed;
    for (const bush of this.bushes) {
      const { sprite, circle } = bush;
      const inside = self && Math.hypot(circle.x - self.x, circle.y - self.y) < circle.radius + 20;
      const alpha = inside ? 0.5 : 0.97;
      sprite.alpha += (alpha - sprite.alpha) * Math.min(1, elapsed / 90);
      bush.rustle = Math.max(0, bush.rustle - elapsed);
      const strength = bush.rustle / RUSTLE_MS;
      const sway = Math.sin(this.time / SWAY_MS + circle.x / 300 + circle.y / 500) * SWAY;
      sprite.rotation = bush.turn + sway + Math.sin(bush.rustle / 28) * 0.09 * strength;
    }
  }
}
