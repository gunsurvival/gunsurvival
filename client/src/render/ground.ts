import { Container, Graphics, Sprite } from "pixi.js";
import type { Textures } from "./textures";

const GRID = 100;
const LITTER_OF_EACH = 14;
const PATCHES = 70;
// Nobody can see further than this past the edge: half of the view in scene.ts.
const BEYOND = 900;
const HEDGE = { apart: 105, rows: 4, size: 230 };

/** The forest floor, and the thick forest around it that nobody gets through. */
export function createGround(
  size: number,
  { litter, bush }: Textures,
): { root: Container; paint(color?: number): void } {
  const ground = new Container();
  ground.addChild(new Graphics().rect(-BEYOND, -BEYOND, size + 2 * BEYOND, size + 2 * BEYOND).fill(0x0b1a0f));
  const plain = new Graphics().rect(0, 0, size, size).fill(0xffffff);
  ground.addChild(plain);
  const floor = new Graphics();

  // All of this only shows movement on the plain ground, so each client may place its own.
  for (let i = 0; i < PATCHES; i++) {
    const [x, y, radius] = [Math.random() * size, Math.random() * size, 60 + Math.random() * 170];
    const outline = Array.from({ length: 9 }, (_, corner) => {
      const angle = (corner / 9) * 2 * Math.PI;
      const reach = radius * (0.7 + Math.random() * 0.5);
      return {
        x: clamp(x + Math.cos(angle) * reach, size),
        y: clamp(y + Math.sin(angle) * reach, size),
        radius: radius * 0.35,
      };
    });
    floor.roundShape(outline, 20).fill({ color: i % 3 ? 0x224536 : 0x1a352a, alpha: 0.75 });
  }
  for (let at = 0; at <= size; at += GRID) floor.moveTo(at, 0).lineTo(at, size).moveTo(0, at).lineTo(size, at);
  floor.stroke({ width: 2, color: 0x2b5342, alpha: 0.55 });
  ground.addChild(floor);

  for (const texture of litter) {
    for (let i = 0; i < LITTER_OF_EACH; i++) {
      const piece = new Sprite({ texture, anchor: 0.5, alpha: 0.6 });
      piece.position.set(Math.random() * size, Math.random() * size);
      piece.rotation = Math.random() * Math.PI * 2;
      ground.addChild(piece);
    }
  }

  // From the outside in, so that the front row is on top.
  for (let row = HEDGE.rows - 1; row >= 0; row--) {
    const out = HEDGE.size * 0.42 + row * HEDGE.apart;
    const tint = [0x5d7a68, 0x47624f, 0x344b3e, 0x26382f][row] ?? 0x26382f;
    for (let along = -out; along <= size + out; along += HEDGE.apart) {
      for (const [x, y] of [
        [along, -out],
        [along, size + out],
        [-out, along],
        [size + out, along],
      ] as const) {
        const tree = new Sprite({ texture: bush, anchor: 0.5, tint });
        tree.setSize(HEDGE.size * (0.85 + Math.random() * 0.35));
        tree.position.set(x + (Math.random() - 0.5) * 30, y + (Math.random() - 0.5) * 30);
        tree.rotation = Math.random() * 7;
        ground.addChild(tree);
      }
    }
  }
  const paint = (color = 0x1d3b2f) => {
    plain.tint = color;
    floor.alpha = color === 0x1d3b2f ? 1 : 0.3;
  };
  paint();
  return { root: ground, paint };
}

function clamp(value: number, size: number) {
  return Math.min(size, Math.max(0, value));
}
