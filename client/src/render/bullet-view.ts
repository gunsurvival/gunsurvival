import { Container, Graphics, Sprite, type Texture } from "pixi.js";
import type { Bullet } from "../game/bullets";
import type { EntityView } from "./entity-layer";

const TAIL = 70;

export class BulletView implements EntityView<Bullet> {
  readonly root = new Container();
  private readonly tail = new Graphics().poly([0, -4, 0, 4, -TAIL, 0]).fill({ color: 0xffd9a0, alpha: 0.45 });
  private flown = 0;
  private last: { x: number; y: number } | undefined;

  constructor(texture: Texture) {
    const bullet = new Sprite({ texture, anchor: 0.5 });
    bullet.scale.set(28 / texture.width);
    this.root.addChild(this.tail, bullet);
  }

  update({ x, y, angle }: Bullet) {
    // The tail grows out of the muzzle, and again out of a rock after a bounce.
    if (this.last) this.flown += Math.hypot(x - this.last.x, y - this.last.y);
    if (this.root.rotation !== angle) this.flown = 0;
    this.last = { x, y };
    this.tail.scale.x = Math.min(1, this.flown / TAIL);
    this.root.position.set(x, y);
    this.root.rotation = angle;
  }
}
