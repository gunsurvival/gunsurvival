import { Container, Graphics, Sprite, type Texture } from "pixi.js";
import type { Pose } from "../game/timeline";
import type { EntityView } from "./entity-layer";

export class PlayerView implements EntityView<Pose> {
  readonly root = new Container();
  private readonly gun: Sprite;

  constructor(head: Texture, gun: Texture, radius: number) {
    this.gun = new Sprite({ texture: gun, anchor: { x: 0.25, y: 0.4 } });
    this.gun.position.x = radius * 1.05;
    this.gun.scale.set((radius * 2.6) / gun.width);
    const hands = new Graphics()
      .circle(radius * 1.15, 4, 8)
      .circle(radius * 1.95, 0, 8)
      .fill(0xffffff)
      .stroke({ width: 2, color: 0x20262b });
    const face = new Sprite({ texture: head, anchor: 0.5 });
    face.setSize(radius * 2);
    this.root.addChild(this.gun, hands, face);
  }

  update({ x, y, aim }: Pose) {
    this.root.position.set(x, y);
    this.root.rotation = aim;
    // The gun is drawn from the side: keep it the right way up when aiming left.
    this.gun.scale.y = Math.abs(this.gun.scale.x) * (Math.cos(aim) < 0 ? -1 : 1);
  }
}
