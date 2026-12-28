import { Container, Graphics } from "pixi.js";

/** The colours of the clown's gun, from its picture. */
const COLORS = [0xed1c24, 0x22b14c, 0x1f9fd0, 0xffd23f, 0xe85dc0];

const MOST_STAINS = 160;
const STAIN_MS = 14_000;

export function randomPaint(): number {
  return COLORS[Math.floor(Math.random() * COLORS.length)] ?? 0xed1c24;
}

/** A splash with a few drops around it. */
export function splash(size: number, color: number): Graphics {
  const g = new Graphics();
  const spikes = 9;
  const outline = Array.from({ length: spikes * 2 }, (_, i) => {
    const angle = (i * Math.PI) / spikes;
    const reach = size * (i % 2 ? 0.55 + Math.random() * 0.15 : 0.75 + Math.random() * 0.35);
    return { x: Math.cos(angle) * reach, y: Math.sin(angle) * reach, radius: size * 0.2 };
  });
  g.roundShape(outline, size * 0.2);
  for (let i = 0; i < 4; i++) {
    const angle = Math.random() * 2 * Math.PI;
    const far = size * (1.1 + Math.random() * 0.4);
    g.circle(Math.cos(angle) * far, Math.sin(angle) * far, size * (0.06 + Math.random() * 0.1));
  }
  return g.fill(color);
}

/** Splashes and footprints on the ground. They fade, and the oldest give way. */
export class Stains {
  readonly root = new Container();
  private readonly stains: { graphics: Graphics; age: number }[] = [];
  private readonly lastStep = new Map<number, { x: number; y: number; left: boolean }>();

  add(x: number, y: number, size: number, color = randomPaint()) {
    const graphics = splash(size, color);
    graphics.position.set(x, y);
    this.root.addChild(graphics);
    this.stains.push({ graphics, age: 0 });
    if (this.stains.length > MOST_STAINS) this.stains.shift()?.graphics.destroy();
  }

  /** Whoever is painted leaves a print every few steps. */
  walk(id: number, x: number, y: number) {
    const last = this.lastStep.get(id);
    const far = last ? Math.hypot(x - last.x, y - last.y) : 0;
    if (last && far < 46) return;
    const left = !last?.left;
    this.lastStep.set(id, { x, y, left });
    if (!last || far > 200) return;
    const side = left ? 14 : -14;
    this.add(x - ((y - last.y) / far) * side, y + ((x - last.x) / far) * side, 9);
  }

  update(elapsed: number) {
    for (const stain of [...this.stains]) {
      stain.age += elapsed;
      stain.graphics.alpha = Math.min(0.85, (STAIN_MS - stain.age) / 3000);
      if (stain.age < STAIN_MS) continue;
      stain.graphics.destroy();
      this.stains.splice(this.stains.indexOf(stain), 1);
    }
  }
}

/** Paint in the player's own eyes, on top of everything. */
export class PaintedScreen {
  readonly root = new Container();
  private painted = false;

  update(painted: boolean, width: number, height: number, elapsed: number) {
    if (painted && !this.painted) this.throwPaint(width, height);
    this.painted = painted;
    for (const blot of [...this.root.children]) {
      blot.alpha -= elapsed / (painted ? 14_000 : 700);
      blot.y += elapsed * 0.006;
      if (blot.alpha <= 0) blot.destroy();
    }
  }

  private throwPaint(width: number, height: number) {
    const unit = Math.min(width, height);
    for (let i = 0; i < 7; i++) {
      const blot = splash(unit * (0.07 + Math.random() * 0.1), randomPaint());
      // Around the middle, so that the player still sees where they are.
      const angle = Math.random() * 2 * Math.PI;
      const far = 0.25 + Math.random() * 0.22;
      blot.position.set(width / 2 + Math.cos(angle) * far * width, height / 2 + Math.sin(angle) * far * height);
      blot.alpha = 0.95;
      this.root.addChild(blot);
    }
  }
}
