import { Container, Graphics } from "pixi.js";
import { OUTLINE } from "./palette";

/** Two feet under a crate that should not have any. */
export class Legs {
  readonly root = new Container();
  phase = 0;
  private readonly feet = [-1, 1].map((side) => {
    const foot = new Graphics()
      .roundRect(-9, -4, 18, 26, 7)
      .fill(0xf0a26b)
      .stroke({ width: 3, color: OUTLINE })
      .roundRect(-12, 14, 24, 12, 6)
      .fill(0xe5484d)
      .stroke({ width: 3, color: OUTLINE });
    foot.x = side * 20;
    return foot;
  });

  constructor() {
    this.root.addChild(...this.feet);
    this.root.y = 30;
  }

  walk(distance: number) {
    this.phase += distance / 14;
    this.feet.forEach((foot, i) => {
      foot.y = Math.max(-8, Math.sin(this.phase + i * Math.PI) * 11);
    });
  }
}
