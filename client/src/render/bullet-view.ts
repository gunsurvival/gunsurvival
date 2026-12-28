import { Container, Graphics, Sprite } from "pixi.js";
import type { Bullet } from "../game/bullets";
import { Gun } from "../game/entities";
import type { EntityView } from "./entity-layer";
import { randomPaint } from "./paint";
import type { Textures } from "./textures";

export class BulletView implements EntityView<Bullet> {
  readonly root = new Container();
  private readonly tail: Graphics;
  private readonly tailLength: number;
  private flown = 0;
  private last: { x: number; y: number } | undefined;

  constructor({ bullet, paintBullet, rocket }: Textures, gun: number) {
    const paint = gun === Gun.PaintGun;
    const size = { [Gun.Bazooka]: 62, [Gun.PaintGun]: 26, [Gun.Uzi]: 20, [Gun.Gatling]: 22, [Gun.AWP]: 36 }[gun] ?? 28;
    this.tailLength = gun === Gun.AWP ? 260 : paint ? 26 : 70;
    const color = paint ? randomPaint() : gun === Gun.Bazooka ? 0xd7dbe0 : 0xffd9a0;
    this.tail = new Graphics().poly([0, -4, 0, 4, -this.tailLength, 0]).fill({ color, alpha: 0.45 });
    const sprite = new Sprite({ texture: paint ? paintBullet : gun === Gun.Bazooka ? rocket : bullet, anchor: 0.5 });
    sprite.scale.set(size / sprite.texture.width);
    if (paint) sprite.tint = color;
    this.root.addChild(this.tail, sprite);
  }

  update({ x, y, angle }: Bullet) {
    // The tail grows out of the muzzle, and again out of a rock after a bounce.
    if (this.last) this.flown += Math.hypot(x - this.last.x, y - this.last.y);
    if (this.root.rotation !== angle) this.flown = 0;
    this.last = { x, y };
    this.tail.scale.x = Math.min(1, this.flown / this.tailLength);
    this.root.position.set(x, y);
    this.root.rotation = angle;
  }
}
