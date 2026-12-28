import { Container, Graphics, Sprite, Text } from "pixi.js";
import { type Crate, type Grave, type Item, ItemKind } from "../game/entities";
import { CRATE_RADIUS } from "../game/rules";
import { cartridge } from "./bullet-shapes";
import type { EntityView } from "./entity-layer";
import { OUTLINE } from "./palette";
import type { Textures } from "./textures";

export class CrateView implements EntityView<Crate> {
  readonly root: Sprite;
  private shake = 0;

  constructor({ crate }: Textures) {
    this.root = new Sprite({ texture: crate, anchor: 0.5 });
    this.root.setSize(CRATE_RADIUS * 2);
  }

  update({ x, y }: Crate, elapsed: number) {
    this.shake = Math.max(0, this.shake - elapsed / 220);
    this.root.position.set(x + Math.sin(this.shake * 22) * this.shake * 7, y);
  }

  hit() {
    this.shake = 1;
  }
}

export class GraveView implements EntityView<Grave> {
  readonly root = new Container();

  constructor({ grave }: Textures, inscription: string) {
    const stone = new Sprite({ texture: grave, anchor: 0.5 });
    stone.scale.set(84 / stone.texture.height);
    const text = new Text({
      text: inscription,
      style: {
        ...{ fontFamily: "Baloo 2, sans-serif", fontSize: 15, fontWeight: "600", fill: 0xe8f0ec, align: "center" },
        stroke: { color: OUTLINE, width: 4, join: "round" },
      },
      anchor: { x: 0.5, y: 0 },
    });
    text.y = 46;
    this.root.addChild(stone, text);
  }

  update({ x, y }: Grave) {
    this.root.position.set(x, y);
  }
}

export class ItemView implements EntityView<Item> {
  readonly root = new Container();
  private readonly picture = new Container();
  private age = Math.random() * 1000;

  constructor(textures: Textures, { kind, which }: Item) {
    const glow = new Graphics().circle(0, 0, 34).fill({ color: 0xffffff, alpha: 0.12 });
    if (kind === ItemKind.Medkit) this.picture.addChild(medkit());
    else if (kind === ItemKind.Box) this.picture.addChild(sized(new Sprite(textures.crateEmpty), 56));
    else if (kind === ItemKind.Gun && textures.guns[which])
      this.picture.addChild(sized(new Sprite(textures.guns[which]), 78));
    else if (kind === ItemKind.Runtime && textures.runtimes[which])
      this.picture.addChild(chip(), sized(new Sprite(textures.runtimes[which]), 46));
    else this.picture.addChild(ammo());
    this.root.addChild(glow, this.picture);
  }

  update({ x, y }: Item, elapsed: number) {
    this.age += elapsed;
    this.root.position.set(x, y);
    this.picture.y = Math.sin(this.age / 260) * 4;
    this.picture.rotation = Math.sin(this.age / 700) * 0.12;
  }
}

function sized(sprite: Sprite, size: number): Sprite {
  sprite.anchor.set(0.5);
  sprite.scale.set(size / Math.max(sprite.texture.width, sprite.texture.height));
  return sprite;
}

/** What a runtime comes on. */
function chip(): Graphics {
  const context = new Graphics();
  for (const at of [-16, 0, 16]) context.rect(at - 4, -39, 8, 78).rect(-39, at - 4, 78, 8);
  return context
    .fill(0xffd23f)
    .stroke({ width: 3, color: OUTLINE })
    .roundRect(-31, -31, 62, 62, 9)
    .fill(0x2f5a49)
    .stroke({ width: 4, color: OUTLINE });
}

function medkit(): Graphics {
  return new Graphics()
    .roundRect(-23, -18, 46, 36, 6)
    .fill(0xf5f7f8)
    .stroke({ width: 4, color: OUTLINE })
    .rect(-5, -12, 10, 24)
    .rect(-12, -5, 24, 10)
    .fill(0xe5484d);
}

function ammo(): Container {
  const pile = new Container();
  pile.addChild(new Graphics().roundRect(-24, 0, 48, 18, 4).fill(0x4a6b3a).stroke({ width: 4, color: OUTLINE }));
  for (const x of [-13, 0, 13]) {
    const round = cartridge();
    round.rotation = -Math.PI / 2;
    round.position.set(x, -9);
    pile.addChildAt(round, 0);
  }
  return pile;
}
