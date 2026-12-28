import { Container, Graphics } from "pixi.js";
import { type Beast, BeastKind } from "../game/entities";
import type { CreatureLook } from "../game/laws";
import { CRATE_RADIUS } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { Legs } from "./legs";
import { LookSprite } from "./look-sprite";
import { OUTLINE } from "./palette";
import type { Textures } from "./textures";
import { colorOf, labelText } from "./zones";

const FLASH_MS = 120;
const BAR_WIDTH = 56;

const SIZE: Record<number, number> = {
  [BeastKind.Daemon]: 92,
  [BeastKind.Crawler]: 62,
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
  [BeastKind.Crawler]: 9,
  [BeastKind.Snake]: 40,
  [BeastKind.Bug]: 6,
};

export type BeastLook = Beast & {
  /** What laws say about it: "" for as always. */
  lookText: string;
  labelText: string;
  tintText: string;
  kindLook: CreatureLook | undefined;
};

export class BeastView implements EntityView<BeastLook> {
  readonly root = new Container();
  private readonly body = new LookSprite();
  private readonly label = labelText(17);
  private readonly legs = new Legs();
  private readonly bar = new Container();
  private readonly barFill = new Graphics().rect(0, 0, BAR_WIDTH, 6).fill(0xe5484d);
  private readonly tail: Tail | undefined;
  private last: { x: number; y: number } | undefined;
  private walked = 0;
  private health = 100;
  private flash = 0;

  constructor(
    private readonly textures: Textures,
    private readonly kind: number,
  ) {
    this.bar.addChild(new Graphics().roundRect(-3, -3, BAR_WIDTH + 6, 12, 3).fill(OUTLINE), this.barFill);
    this.legs.root.visible = kind === BeastKind.Runaway;
    if (kind === BeastKind.Snake) this.tail = new Tail();
    if (this.tail) this.root.addChild(this.tail.root);
    this.root.addChild(this.legs.root, this.body, this.bar, this.label);
  }

  update({ x, y, aim, health, size, lookText, labelText: text, tintText, kindLook }: BeastLook, elapsed: number) {
    const look = lookText || kindLook?.look || "";
    // A picture is a bit larger than what bullets hit.
    const side = look !== "" && kindLook ? kindLook.radius * 2.3 : (SIZE[this.kind] ?? 80);
    this.body.dress(look, side, this.textures.beasts[this.kind] ?? this.textures.bandit);
    this.root.scale.set(size / 100);
    this.bar.position.set(-BAR_WIDTH / 2, -side / 2 - 18);
    this.label.y = -side / 2 - (health < 100 ? 34 : 14);
    if (this.label.text !== text) this.label.text = text;
    const distance = this.last ? Math.hypot(x - this.last.x, y - this.last.y) : 0;
    this.last = { x, y };
    this.walked += distance;
    this.root.position.set(x, y);
    const waddle = look === "" ? FROM_ABOVE[this.kind] : kindLook?.turns ? 30 : undefined;
    if (this.tail) this.tail.root.visible = look === "";
    if (waddle !== undefined) {
      this.body.rotation = aim + Math.sin(this.walked / waddle) * 0.12;
      this.tail?.follow(x, y, aim);
    } else if (this.kind === BeastKind.Crab && look === "") {
      // Sideways, as crabs do.
      this.body.rotation = Math.sin(this.walked / 12) * 0.1;
      this.body.x = Math.sin(this.walked / 24) * 7;
    } else {
      // The others bounce. The clown looks left or right.
      this.legs.walk(distance);
      this.body.rotation = Math.sin(this.walked / 16) * 0.16;
      this.body.y = -Math.abs(Math.sin(this.walked / 16)) * 7;
      if (this.kind === BeastKind.Clown || look !== "") this.body.face(aim);
    }
    if (health < this.health) this.flash = FLASH_MS;
    this.health = health;
    this.flash = Math.max(0, this.flash - elapsed);
    this.body.tint = this.flash > 0 ? 0xff6b6b : colorOf(tintText);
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
