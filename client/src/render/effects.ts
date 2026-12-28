import { Container, FillGradient, Graphics, Text } from "pixi.js";
import { Gun } from "../game/entities";
import type { Point } from "../game/rules";
import { OUTLINE, PAINTS } from "./palette";

type Particle = {
  graphics: Container;
  vx: number;
  vy: number;
  spin: number;
  age: number;
  ms: number;
  grow: number;
  steady: boolean;
};

const BRASS = 0xf2b134;
const GLOW = new FillGradient({
  type: "radial",
  colorStops: [
    { offset: 0, color: "rgb(255 190 90 / 0.55)" },
    { offset: 0.4, color: "rgb(255 150 60 / 0.2)" },
    { offset: 1, color: "rgb(255 130 40 / 0)" },
  ],
});
const WOOD = [0xb5651d, 0x8a4413, 0xd08a45];

/** Short flashes and flying bits that belong to no entity. */
export class Effects {
  readonly root = new Container();
  private readonly particles: Particle[] = [];

  shot({ x, y }: Point, angle: number, gun: number) {
    if (gun === Gun.PaintGun) return;
    const size = { [Gun.AWP]: 40, [Gun.Shotgun]: 38, [Gun.Bazooka]: 46, [Gun.Uzi]: 18, [Gun.Gatling]: 22 }[gun] ?? 26;
    const flash = new Graphics().star(size * 0.7, 0, 5, size, size * 0.4).fill(0xffe08a);
    flash.rotation = angle;
    this.add(flash, x, y, { ms: 60 });
    if (gun !== Gun.Bazooka) this.shell(x, y, angle, gun === Gun.Shotgun ? 0xe5484d : BRASS);
  }

  /** Lights up the night for a moment. */
  light({ x, y }: Point, radius: number, ms: number) {
    const glow = new Graphics({ blendMode: "add" }).circle(0, 0, radius).fill(GLOW);
    this.add(glow, x, y, { ms });
  }

  /** Flies out to the right of the gun. */
  private shell(x: number, y: number, angle: number, color: number) {
    const shell = new Graphics().rect(-6, -3, 12, 6).fill(color).stroke({ width: 2, color: OUTLINE });
    shell.rotation = Math.random() * 6;
    const side = angle + Math.PI / 2 + (Math.random() - 0.5) * 0.7;
    const speed = 0.16 + Math.random() * 0.12;
    this.add(shell, x - Math.cos(angle) * 34, y - Math.sin(angle) * 34, {
      ...{ ms: 620, vx: Math.cos(side) * speed, vy: Math.sin(side) * speed },
      spin: 0.03 * (Math.random() - 0.5),
    });
  }

  /** Tells the shooter that it was their bullet. */
  marker({ x, y }: Point) {
    const cross = new Graphics();
    for (const turn of [1, 3, 5, 7].map((eighth) => (eighth * Math.PI) / 4)) {
      const [cos, sin] = [Math.cos(turn), Math.sin(turn)];
      cross.moveTo(cos * 13, sin * 13).lineTo(cos * 26, sin * 26);
    }
    cross.stroke({ width: 9, color: OUTLINE, cap: "round" }).stroke({ width: 5, color: 0xffffff, cap: "round" });
    this.add(cross, x, y, { ms: 170, grow: 0.35 });
  }

  sparks({ x, y }: Point, angle: number) {
    this.burst(x, y, 5, [0xd7dbe0, 0xffe08a], { speed: 0.16, size: 4, ms: 220, angle: angle + Math.PI, spread: 1.4 });
  }

  blood({ x, y }: Point, angle: number) {
    this.burst(x, y, 8, [0xe5484d, 0xb3262b], { speed: 0.2, size: 5, ms: 320, angle, spread: 1.6 });
  }

  splinters({ x, y }: Point, count: number) {
    this.burst(x, y, count, WOOD, { speed: 0.3, size: 9, ms: 480 });
  }

  confetti({ x, y }: Point) {
    this.burst(x, y, 34, PAINTS, { speed: 0.42, size: 7, ms: 900 });
  }

  explosion({ x, y }: Point) {
    this.add(new Graphics().circle(0, 0, 90).fill(0xffe08a), x, y, { ms: 130, grow: 1.2 });
    this.add(new Graphics().circle(0, 0, 120).fill({ color: 0xff7b2e, alpha: 0.8 }), x, y, { ms: 260, grow: 0.7 });
    this.add(new Graphics().circle(0, 0, 150).stroke({ width: 12, color: 0xffffff, alpha: 0.7 }), x, y, {
      ms: 320,
      grow: 0.6,
    });
    this.burst(x, y, 26, [0x3b3f45, 0xff7b2e, 0x6b7078], { speed: 0.5, size: 13, ms: 700 });
  }

  puff({ x, y }: Point, color: number) {
    this.burst(x, y, 9, [color], { speed: 0.1, size: 12, ms: 600 });
  }

  /** Words that float up from somebody. */
  say({ x, y }: Point, text: string) {
    const words = new Text({
      text,
      style: {
        fontFamily: "Bungee, sans-serif",
        fontSize: 24,
        fill: 0xffd23f,
        stroke: { color: OUTLINE, width: 7, join: "round" },
      },
      anchor: 0.5,
    });
    this.add(words, x, y - 70, { ms: 1500, vy: -0.07 });
  }

  /** Where a rocket is about to land. */
  target({ x, y }: Point, radius: number, ms: number) {
    const mark = new Graphics()
      .circle(0, 0, radius)
      .fill({ color: 0xe5484d, alpha: 0.2 })
      .stroke({ width: 6, color: 0xe5484d })
      .poly([-20, -14, -14, -20, 20, 14, 14, 20])
      .poly([20, -14, 14, -20, -20, 14, -14, 20])
      .fill(0xe5484d);
    this.add(mark, x, y, { ms, spin: 0.0015, steady: true });
    const shadow = new Graphics().ellipse(0, 0, 46, 46).fill({ color: OUTLINE, alpha: 0.45 });
    shadow.scale.set(0.2);
    this.add(shadow, x, y, { ms, grow: 0.8, steady: true });
  }

  /** What a rocket leaves behind. */
  smoke({ x, y }: Point) {
    const size = 7 + Math.random() * 6;
    const cloud = new Graphics().circle(0, 0, size).fill({ color: 0xd7dbe0, alpha: 0.7 });
    this.add(cloud, x + (Math.random() - 0.5) * 8, y + (Math.random() - 0.5) * 8, { ms: 650, grow: 1.4 });
  }

  update(elapsed: number) {
    for (const p of [...this.particles]) {
      p.age += elapsed;
      const left = 1 - p.age / p.ms;
      if (left <= 0) {
        p.graphics.destroy();
        this.particles.splice(this.particles.indexOf(p), 1);
        continue;
      }
      if (!p.steady) p.graphics.alpha = Math.min(1, left * 1.6);
      p.graphics.x += p.vx * elapsed * left;
      p.graphics.y += p.vy * elapsed * left;
      p.graphics.rotation += p.spin * elapsed;
      p.graphics.scale.set(1 + p.grow * (1 - left));
    }
  }

  private burst(
    x: number,
    y: number,
    count: number,
    colors: number[],
    look: { speed: number; size: number; ms: number; angle?: number; spread?: number },
  ) {
    const { speed, size, ms, angle = 0, spread = 2 * Math.PI } = look;
    for (let i = 0; i < count; i++) {
      const s = size * (0.5 + Math.random());
      const bit = new Graphics().rect(-s / 2, -s / 3, s, s / 1.5).fill(colors[i % colors.length] ?? 0xffffff);
      const direction = angle + (Math.random() - 0.5) * spread;
      const v = speed * (0.4 + Math.random());
      const vx = Math.cos(direction) * v;
      this.add(bit, x, y, {
        ms: ms * (0.6 + Math.random() * 0.6),
        vx,
        vy: Math.sin(direction) * v,
        spin: (Math.random() - 0.5) * 0.02,
      });
    }
  }

  private add(graphics: Container, x: number, y: number, how: Partial<Particle> & { ms: number }) {
    graphics.position.set(x, y);
    this.root.addChild(graphics);
    this.particles.push({ graphics, vx: 0, vy: 0, spin: 0, age: 0, grow: 0, steady: false, ...how });
  }
}
