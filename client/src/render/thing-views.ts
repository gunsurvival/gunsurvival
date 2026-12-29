import { Container, Graphics, Sprite, Text } from "pixi.js";
import { type Crate, type Grave, type Item, ItemKind, type Sign } from "../game/entities";
import type { Laws } from "../game/laws";
import { CRATE_RADIUS } from "../game/rules";
import { cartridge } from "./bullet-shapes";
import type { EntityView } from "./entity-layer";
import { LookSprite } from "./look-sprite";
import { OUTLINE } from "./palette";
import type { Textures } from "./textures";

export class CrateView implements EntityView<Crate> {
  readonly root = new LookSprite();
  private shake = 0;

  constructor({ crate }: Textures, laws: Laws) {
    this.root.dress(laws.look("crate"), CRATE_RADIUS * 2, crate);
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
  private readonly text: Text;

  constructor(
    { grave }: Textures,
    private readonly laws: Laws,
    inscription: string,
  ) {
    const stone = new LookSprite();
    stone.dress(laws.look("grave"), 84, grave);
    this.text = new Text({
      text: inscription,
      style: {
        ...{ fontFamily: "Baloo 2, sans-serif", fontSize: 15, fontWeight: "600", fill: 0xe8f0ec, align: "center" },
        stroke: { color: OUTLINE, width: 4, join: "round" },
      },
      anchor: { x: 0.5, y: 0 },
    });
    this.text.y = 46;
    this.root.addChild(stone, this.text);
  }

  update({ x, y, law }: Grave) {
    const inscription = this.laws.word(law);
    if (law !== 0 && this.text.text !== inscription) this.text.text = inscription;
    this.root.position.set(x, y);
  }

  /** Two that stand close would write over each other, so only the nearest one speaks. */
  speak(aloud: boolean) {
    this.text.visible = aloud;
  }
}

const SIGN = { width: 104, height: 62 };

/** Knows everything, if one stands still to read it. */
export class SignView implements EntityView<Sign> {
  readonly root = new Container();
  private readonly open = board(0xf58025, "?");
  private readonly closed = board(0x6b7078, "closed");
  private readonly progress = new Graphics().rect(0, 0, SIGN.width - 16, 8).fill(0x58c472);

  constructor() {
    const post = new Graphics().rect(-6, 16, 12, 44).fill(0x8a4413).stroke({ width: 4, color: OUTLINE });
    this.progress.position.set(8 - SIGN.width / 2, 14);
    this.root.addChild(post, this.open, this.closed, this.progress);
  }

  update({ x, y, closed, read }: Sign) {
    this.root.position.set(x, y);
    this.open.visible = closed === 0;
    this.closed.visible = closed === 1;
    this.progress.visible = read > 0;
    this.progress.scale.x = read / 100;
  }
}

function board(color: number, word: string): Container {
  const { width, height } = SIGN;
  const words = new Text({
    text: word,
    style: {
      ...{ fontFamily: "Bungee, sans-serif", fontSize: word.length > 1 ? 17 : 34, fill: 0xffffff },
      stroke: { color: OUTLINE, width: 5, join: "round" },
    },
    anchor: 0.5,
  });
  words.y = -12;
  const wood = new Graphics()
    .roundRect(-width / 2, -height / 2 - 10, width, height, 8)
    .fill(color)
    .stroke({ width: 5, color: OUTLINE });
  const both = new Container();
  both.addChild(wood, words);
  return both;
}

export class ItemView implements EntityView<Item> {
  readonly root = new Container();
  private readonly picture = new Container();
  private age = Math.random() * 1000;

  constructor(textures: Textures, laws: Laws, { kind, which }: Item) {
    const look = lookOf(laws, kind, which);
    const glow = new Graphics().circle(0, 0, 34).fill({ color: 0xffffff, alpha: 0.12 });
    if (look !== "") {
      const picture = new LookSprite();
      picture.dress(look, kind === ItemKind.Gun ? 72 : 56);
      this.picture.addChild(picture);
    } else if (kind === ItemKind.Medkit) this.picture.addChild(medkit());
    else if (kind === ItemKind.Box) this.picture.addChild(sized(new Sprite(textures.crateEmpty), 56));
    else if (kind === ItemKind.Gun && textures.guns[which])
      this.picture.addChild(sized(new Sprite(textures.guns[which]), 78));
    else if (kind === ItemKind.Runtime && textures.runtimes[which])
      this.picture.addChild(chip(), sized(new Sprite(textures.runtimes[which]), 46));
    else if (kind === ItemKind.Cookie) this.picture.addChild(cookie());
    else if (kind === ItemKind.Sudo) this.picture.addChild(terminal());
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

function lookOf(laws: Laws, kind: number, which: number): string {
  if (kind === ItemKind.Gun) return laws.gun(which)?.held ?? "";
  const names: Record<number, string> = {
    [ItemKind.Medkit]: "medkit",
    [ItemKind.Ammo]: "ammo",
    [ItemKind.Box]: "box",
    [ItemKind.Cookie]: "cookie",
  };
  return laws.look(names[kind] ?? "");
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

/** With great power. */
function terminal(): Container {
  const both = new Container();
  const prompt = new Text({
    text: "sudo",
    style: { fontFamily: "Bungee, sans-serif", fontSize: 17, fill: 0x7dff9a },
    anchor: 0.5,
  });
  const screen = new Graphics()
    .roundRect(-36, -24, 72, 48, 7)
    .fill(0x11181d)
    .stroke({ width: 5, color: 0xffd23f })
    .roundRect(-40, -28, 80, 56, 9)
    .stroke({ width: 4, color: OUTLINE });
  both.addChild(screen, prompt);
  return both;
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

/** Somebody tried it already. */
function cookie(): Graphics {
  return new Graphics()
    .moveTo(10, -21)
    .arc(0, 0, 24, -1.1, -0.15, true)
    .quadraticCurveTo(12, -2, 13, -9)
    .quadraticCurveTo(4, -11, 10, -21)
    .fill(0xd99a4e)
    .stroke({ width: 4, color: OUTLINE, join: "round" })
    .circle(-9, -9, 4.5)
    .circle(-11, 7, 4)
    .circle(2, 13, 4.5)
    .circle(1, 1, 3.5)
    .circle(14, 9, 3)
    .fill(0x5b3216);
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
