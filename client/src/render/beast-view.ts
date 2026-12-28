import { Container, Graphics, Sprite } from "pixi.js";
import { type Beast, BeastKind } from "../game/entities";
import { CRATE_RADIUS } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { Legs } from "./legs";
import type { Textures } from "./textures";

const FLASH_MS = 120;
const BAR_WIDTH = 56;

const SIZE: Record<number, number> = {
  [BeastKind.Wolf]: 92,
  [BeastKind.Spider]: 62,
  [BeastKind.Clown]: 104,
  [BeastKind.Runaway]: CRATE_RADIUS * 2,
};

export class BeastView implements EntityView<Beast> {
  readonly root = new Container();
  private readonly body: Sprite;
  private readonly legs = new Legs();
  private readonly bar = new Container();
  private readonly barFill = new Graphics().rect(0, 0, BAR_WIDTH, 6).fill(0xe5484d);
  private last: { x: number; y: number } | undefined;
  private walked = 0;
  private health = 100;
  private flash = 0;

  constructor(
    { clown, spider, wolf, crate }: Textures,
    private readonly kind: number,
  ) {
    const texture = { [BeastKind.Wolf]: wolf, [BeastKind.Spider]: spider, [BeastKind.Clown]: clown }[kind] ?? crate;
    this.body = new Sprite({ texture, anchor: 0.5 });
    const size = SIZE[kind] ?? 80;
    this.body.scale.set(size / Math.max(texture.width, texture.height));
    this.bar.addChild(new Graphics().roundRect(-3, -3, BAR_WIDTH + 6, 12, 3).fill(0x20262b), this.barFill);
    this.bar.position.set(-BAR_WIDTH / 2, -size / 2 - 18);
    this.legs.root.visible = kind === BeastKind.Runaway;
    this.root.addChild(this.legs.root, this.body, this.bar);
  }

  update({ x, y, aim, health }: Beast, elapsed: number) {
    const distance = this.last ? Math.hypot(x - this.last.x, y - this.last.y) : 0;
    this.last = { x, y };
    this.walked += distance;
    this.root.position.set(x, y);
    if (this.kind === BeastKind.Wolf || this.kind === BeastKind.Spider) {
      this.body.rotation = aim + Math.sin(this.walked / (this.kind === BeastKind.Wolf ? 26 : 9)) * 0.12;
    } else {
      // The clown bounces, and looks left or right.
      this.legs.walk(distance);
      this.body.rotation = Math.sin(this.walked / 16) * 0.16;
      this.body.y = -Math.abs(Math.sin(this.walked / 16)) * 7;
      if (this.kind === BeastKind.Clown) {
        this.body.scale.x = Math.abs(this.body.scale.x) * (Math.cos(aim) < 0 ? -1 : 1);
      }
    }
    if (health < this.health) this.flash = FLASH_MS;
    this.health = health;
    this.flash = Math.max(0, this.flash - elapsed);
    this.body.tint = this.flash > 0 ? 0xff6b6b : 0xffffff;
    this.bar.visible = health < 100;
    this.barFill.scale.x = health / 100;
  }
}
