import { Container, Sprite, type Texture } from "pixi.js";

/** A bug crawls over the player's own screen, right where they want to look. */
export class BugScreen {
  readonly root = new Container({ visible: false });
  private readonly bug: Sprite;
  private age = 0;
  private last = { x: 0, y: 0 };

  constructor(texture: Texture) {
    this.bug = new Sprite({ texture, anchor: 0.5 });
    this.root.addChild(this.bug);
  }

  update(bugged: boolean, width: number, height: number, elapsed: number) {
    this.root.visible = bugged;
    if (!bugged) return;
    this.age += elapsed;
    const t = this.age / 1000;
    const x = width * (0.5 + 0.34 * Math.sin(t * 0.83) + 0.08 * Math.sin(t * 3.1));
    const y = height * (0.5 + 0.32 * Math.sin(t * 1.21 + 1) + 0.06 * Math.cos(t * 3.7));
    this.bug.setSize(Math.min(width, height) * 0.42);
    this.bug.position.set(x, y);
    this.bug.rotation = Math.atan2(y - this.last.y, x - this.last.x) + Math.sin(t * 22) * 0.06;
    this.last = { x, y };
  }
}
