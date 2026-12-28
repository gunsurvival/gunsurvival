import { Container, Graphics } from "pixi.js";
import type { Effect } from "../game/bullets";

const looks = {
  shot: { ms: 60, draw: () => new Graphics().star(14, 0, 5, 22, 9).fill(0xffe08a) },
  impact: { ms: 160, draw: () => new Graphics().star(0, 0, 6, 14, 5).fill(0xd7dbe0) },
  hit: { ms: 200, draw: () => new Graphics().star(0, 0, 7, 24, 9).fill(0xe5484d) },
};

/** Short flashes that belong to no entity. */
export class Effects {
  readonly root = new Container();
  private readonly running: { graphics: Graphics; age: number; ms: number }[] = [];

  add({ kind, x, y, angle }: Effect) {
    const { ms, draw } = looks[kind];
    const graphics = draw();
    graphics.position.set(x, y);
    graphics.rotation = angle;
    this.root.addChild(graphics);
    this.running.push({ graphics, age: 0, ms });
  }

  update(elapsed: number) {
    for (const effect of [...this.running]) {
      effect.age += elapsed;
      const left = 1 - effect.age / effect.ms;
      if (left <= 0) {
        effect.graphics.destroy();
        this.running.splice(this.running.indexOf(effect), 1);
        continue;
      }
      effect.graphics.alpha = left;
      effect.graphics.scale.set(1.3 - 0.5 * left);
    }
  }
}
