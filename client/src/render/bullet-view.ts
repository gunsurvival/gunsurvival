import { Container, Graphics } from "pixi.js";
import type { Bullet } from "../game/bullets";
import { Gun } from "../game/entities";
import { bulletShape } from "./bullet-shapes";
import type { EntityView } from "./entity-layer";
import { LookSprite } from "./look-sprite";
import { randomPaint } from "./paint";
import { OUTLINE } from "./palette";

const SHADOW_DROP = 13;

/** A bullet with a streak behind it, and its shadow on the ground below. */
export class BulletView implements EntityView<Bullet> {
  readonly root = new Container();
  private readonly flying = new Container();
  private readonly shadow: Graphics;
  private readonly tail: Graphics;
  private readonly tailLength: number;
  private flown = 0;
  private age = 0;
  private last: { x: number; y: number } | undefined;

  private readonly picture: LookSprite | undefined;

  /**
   * @param look what a law made of it, or ""
   * @param radius how much larger than a point it is
   */
  constructor(
    private readonly gun: number,
    look: string,
    radius: number,
  ) {
    const { body, tail } = bulletShape(gun);
    this.tailLength = tail.length;
    const half = tail.width / 2;
    this.tail = new Graphics()
      .poly([0, -half, 0, half, -tail.length, 0])
      .fill({ color: tail.color, alpha: 0.45 })
      .poly([0, -half * 0.45, 0, half * 0.45, -tail.length * 0.55, 0])
      .fill({ color: 0xffffff, alpha: 0.65 });
    const bullet = new Graphics(body);
    if (gun === Gun.PaintGun) bullet.tint = this.tail.tint = randomPaint();
    this.shadow = new Graphics().ellipse(0, 0, body.bounds.width / 2, body.bounds.height / 3).fill(OUTLINE);
    this.shadow.alpha = 0.28;
    this.shadow.y = SHADOW_DROP;
    if (look !== "") {
      this.picture = new LookSprite();
      const side = Math.max(34, radius * 2.3);
      this.picture.dress(look, side);
      this.tail.x = -side / 3; // out of its back, not across it
      this.flying.addChild(this.tail, this.picture);
    } else {
      // A larger bullet is the same one, larger.
      bullet.scale.set(Math.max(1, (radius * 2) / body.bounds.height));
      this.flying.addChild(this.tail, bullet);
    }
    this.root.addChild(this.shadow, this.flying);
  }

  update({ x, y, angle }: Bullet, elapsed: number) {
    this.age += elapsed;
    // The tail grows out of the muzzle, and again out of a rock after a bounce.
    if (this.last) this.flown += Math.hypot(x - this.last.x, y - this.last.y);
    if (this.flying.rotation !== angle) this.flown = 0;
    this.last = { x, y };
    const grown = Math.min(1, this.flown / this.tailLength);
    this.root.position.set(x, y);
    this.shadow.rotation = this.flying.rotation = angle;
    this.picture?.upright(angle);
    if (this.gun === Gun.Bazooka) {
      // The tail is its flame.
      this.tail.position.x = -26;
      this.tail.scale.set(grown * (0.75 + Math.random() * 0.5), 0.8 + Math.random() * 0.4);
    } else this.tail.scale.x = grown;
    if (this.gun === Gun.PaintGun) {
      const wobble = Math.sin(this.age / 28) * 0.16;
      this.flying.scale.set(1 + wobble, 1 - wobble);
    }
  }
}
