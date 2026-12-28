import { Container, Graphics, Sprite, type Texture } from "pixi.js";

const GRID = 100;
const LITTER_OF_EACH = 14;

export function createGround(width: number, height: number, litter: Texture[]): Container {
  const grid = new Graphics().rect(0, 0, width, height).fill(0x1d3b2f);
  for (let x = 0; x <= width; x += GRID) grid.moveTo(x, 0).lineTo(x, height);
  for (let y = 0; y <= height; y += GRID) grid.moveTo(0, y).lineTo(width, y);
  grid.stroke({ width: 2, color: 0x234738 });

  // Leaves and gravel show movement on the plain ground. They are only for looks,
  // so each client may place its own.
  const ground = new Container();
  ground.addChild(grid);
  for (const texture of litter.flatMap((t) => Array<Texture>(LITTER_OF_EACH).fill(t))) {
    const piece = new Sprite({ texture, anchor: 0.5, alpha: 0.6 });
    piece.position.set(Math.random() * width, Math.random() * height);
    piece.rotation = Math.random() * Math.PI * 2;
    ground.addChild(piece);
  }
  return ground;
}
