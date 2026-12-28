import { Container, Graphics, Sprite } from "pixi.js";
import { type Beast, BeastKind } from "../game/entities";
import { CRATE_RADIUS } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { Legs } from "./legs";
import { OUTLINE } from "./palette";
import type { Textures } from "./textures";

const FLASH_MS = 120;
const BAR_WIDTH = 56;

const SIZE: Record<number, number> = {
  [BeastKind.Wolf]: 92,
  [BeastKind.Spider]: 62,
  [BeastKind.Clown]: 104,
  [BeastKind.Runaway]: CRATE_RADIUS * 2,
  [BeastKind.Gopher]: 104,
  [BeastKind.Goroutine]: 66,
  [BeastKind.Cup]: 124,
  [BeastKind.Package]: 122,
  [BeastKind.Crab]: 112,
  [BeastKind.Snake]: 86,
  [BeastKind.Elephant]: 146,
  [BeastKind.Pod]: 98,
  [BeastKind.Bug]: 54,
};

/** Those drawn from above turn to where they go. The number is how long their steps are. */
const FROM_ABOVE: Record<number, number> = {
  [BeastKind.Wolf]: 26,
  [BeastKind.Spider]: 9,
  [BeastKind.Snake]: 40,
  [BeastKind.Bug]: 6,
};

export class BeastView implements EntityView<Beast> {
  readonly root = new Container();
  private readonly body: Sprite;
  private readonly legs = new Legs();
  private readonly bar = new Container();
  private readonly barFill = new Graphics().rect(0, 0, BAR_WIDTH, 6).fill(0xe5484d);
  private readonly tail: Tail | undefined;
  private last: { x: number; y: number } | undefined;
  private walked = 0;
  private health = 100;
  private flash = 0;

  constructor(
    { beasts, bandit }: Textures,
    private readonly kind: number,
  ) {
    const texture = beasts[kind] ?? bandit;
    this.body = new Sprite({ texture, anchor: 0.5 });
    const size = SIZE[kind] ?? 80;
    this.body.scale.set(size / Math.max(texture.width, texture.height));
    this.bar.addChild(new Graphics().roundRect(-3, -3, BAR_WIDTH + 6, 12, 3).fill(OUTLINE), this.barFill);
    this.bar.position.set(-BAR_WIDTH / 2, -size / 2 - 18);
    this.legs.root.visible = kind === BeastKind.Runaway;
    if (kind === BeastKind.Snake) this.tail = new Tail();
    if (this.tail) this.root.addChild(this.tail.root);
    this.root.addChild(this.legs.root, this.body, this.bar);
  }

  update({ x, y, aim, health }: Beast, elapsed: number) {
    const distance = this.last ? Math.hypot(x - this.last.x, y - this.last.y) : 0;
    this.last = { x, y };
    this.walked += distance;
    this.root.position.set(x, y);
    const waddle = FROM_ABOVE[this.kind];
    if (waddle !== undefined) {
      this.body.rotation = aim + Math.sin(this.walked / waddle) * 0.12;
      this.tail?.follow(x, y, aim);
    } else if (this.kind === BeastKind.Crab) {
      // Sideways, as crabs do.
      this.body.rotation = Math.sin(this.walked / 12) * 0.1;
      this.body.x = Math.sin(this.walked / 24) * 7;
    } else {
      // The others bounce. The clown looks left or right.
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

const SEGMENTS = 11;
const APART = 21;
const STRIPES = [0x4584b6, 0xffd43b];

/** The rest of a snake, which goes where the head has been. */
class Tail {
  readonly root = new Container();
  private readonly segments = Array.from({ length: SEGMENTS }, (_, i) =>
    new Graphics()
      .circle(0, 0, 23 - i * 1.6)
      .fill(STRIPES[i % 2] ?? 0)
      .stroke({ width: 4, color: OUTLINE }),
  );
  private readonly joints: { x: number; y: number }[] = [];

  constructor() {
    // The tip first, so that the neck is on top.
    this.root.addChild(...this.segments.toReversed());
  }

  follow(x: number, y: number, aim: number) {
    let ahead = { x, y };
    this.segments.forEach((segment, i) => {
      // Each is pulled along by the one in front of it.
      const at = this.joints[i] ?? { x: x - Math.cos(aim) * APART * (i + 1), y: y - Math.sin(aim) * APART * (i + 1) };
      const distance = Math.hypot(at.x - ahead.x, at.y - ahead.y) || 1;
      const pull = Math.min(1, APART / distance);
      at.x = ahead.x + (at.x - ahead.x) * pull;
      at.y = ahead.y + (at.y - ahead.y) * pull;
      this.joints[i] = at;
      segment.position.set(at.x - x, at.y - y);
      ahead = at;
    });
  }
}
