import { Container, Graphics, Sprite, Text } from "pixi.js";
import { gunSprites } from "../assets/looks";
import type { Player } from "../game/entities";
import { CRATE_RADIUS, PLAYER_RADIUS as RADIUS } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { type GunShape, gunShape } from "./gun-shapes";
import { Legs } from "./legs";
import { LookSprite } from "./look-sprite";
import { OUTLINE } from "./palette";
import type { Textures } from "./textures";
import { colorOf, labelText } from "./zones";

const FLASH_MS = 120;
const KICK_MS = 90;
const BAR = { width: 72, height: 8, above: RADIUS + 24 };

/** Drawn as a player, but with these for the player themselves too. */
export type PlayerLook = Player & {
  name: string;
  /** What laws say about it: "" for as always. */
  lookText: string;
  labelText: string;
  tintText: string;
  gunLook: string;
};

export class PlayerView implements EntityView<PlayerLook> {
  readonly root = new Container();
  private readonly body = new Container();
  private readonly face = new LookSprite();
  private readonly thing = new LookSprite();
  private readonly label = labelText(17);
  private readonly arm = new Container();
  private readonly gun = new Graphics();
  private readonly frontHand = drawHand();
  private held: { kind: number; look: string; shape: GunShape | undefined } = { kind: 0, look: "", shape: undefined };
  // Whoever has a runtime wears it on the head.
  private readonly mascot = new Sprite({ anchor: { x: 0.5, y: 0.78 }, scale: 0.17 });
  private runtime = 0;
  private readonly shield = new Graphics().circle(0, 0, RADIUS + 9).stroke({ width: 4, color: 0xffffff, alpha: 0.75 });
  // A tint alone turns a cop black. Around them it can be told apart from afar. A picture of a law gets a
  // ring only, because it is often of the same color.
  private readonly colors = new Graphics()
    .circle(0, 0, RADIUS + 9)
    .fill(0xffffff)
    .stroke({ width: 4, color: OUTLINE });
  private readonly ring = new Graphics()
    .circle(0, 0, RADIUS + 9)
    .stroke({ width: 10, color: OUTLINE })
    .circle(0, 0, RADIUS + 9)
    .stroke({ width: 5, color: 0xffffff });
  private readonly hand = drawHand();
  private readonly crown = drawCrown();
  private readonly box: Sprite;
  private readonly legs = new Legs();
  private readonly bar = new Container();
  private readonly barFill = new Graphics().rect(0, 0, BAR.width, BAR.height).fill(0xe5484d);
  private readonly name = new Text({
    style: { fontFamily: "Baloo 2, sans-serif", fontSize: 18, fontWeight: "700", fill: 0xffffff },
    anchor: { x: 0.5, y: 1 },
  });
  private last: { x: number; y: number } | undefined;
  private health = 0;
  private flash = 0;
  private kick = 0;
  private nod = 0;
  private shieldAge = 0;

  constructor(
    private readonly textures: Textures,
    private readonly isSelf: boolean,
  ) {
    this.gun.x = this.hand.x = RADIUS * 1.05;
    // A little to the side, where a shoulder would be.
    this.arm.y = 7;
    this.thing.x = RADIUS * 1.5;
    this.arm.addChild(this.gun, this.thing, this.hand, this.frontHand);
    this.body.addChild(this.arm, this.face);

    this.box = new Sprite({ texture: textures.crate, anchor: 0.5 });
    this.box.setSize(CRATE_RADIUS * 2);
    this.crown.y = -RADIUS - 4;

    const { width, height } = BAR;
    this.bar.addChild(new Graphics().roundRect(-3, -3, width + 6, height + 6, 3).fill(OUTLINE), this.barFill);
    this.bar.position.set(-width / 2, -BAR.above);
    this.name.style.stroke = { color: OUTLINE, width: 4, join: "round" };
    this.root.addChild(
      this.legs.root,
      this.colors,
      this.ring,
      this.body,
      this.mascot,
      this.box,
      this.shield,
      this.crown,
      this.bar,
      this.name,
      this.label,
    );
  }

  update(player: PlayerLook, elapsed: number) {
    const { x, y, aim, health, gun, boxed, painted, crowned } = player;
    const walked = this.last ? Math.hypot(x - this.last.x, y - this.last.y) : 0;
    this.last = { x, y };
    this.root.position.set(x, y);
    this.root.scale.set(player.size / 100);
    this.body.rotation = aim;
    const { lookText, gunLook, maxHealth } = player;
    this.face.dress(lookText, RADIUS * 2, this.isSelf ? this.textures.bandit : this.textures.cop);
    // Pictures from above turn with the gun. All others stay on their feet.
    const fromAbove = lookText === "" || lookText === "sprite:cop" || lookText === "sprite:bandit";
    this.face.rotation = fromAbove ? 0 : -aim;
    if (!fromAbove) this.face.face(aim);

    if (gun !== this.held.kind || gunLook !== this.held.look) this.take(gun, gunLook);
    if (this.thing.visible) this.thing.upright(aim);
    this.kick = Math.max(0, this.kick - elapsed);
    this.arm.x = -(this.held.shape?.kick ?? 0) * (this.kick / KICK_MS);

    if (player.runtime !== this.runtime) {
      this.runtime = player.runtime;
      const texture = this.textures.runtimes[player.runtime];
      if (texture) this.mascot.texture = texture;
    }
    this.mascot.visible = this.runtime !== 0 && boxed === 0;
    this.nod += walked;
    this.mascot.rotation = Math.sin(this.nod / 22) * 0.16;

    this.body.visible = boxed === 0;
    this.box.visible = boxed !== 0;
    this.legs.root.visible = boxed !== 0 && walked > 0.2;
    if (boxed !== 0) {
      this.legs.walk(walked);
      this.box.rotation = walked > 0.2 ? Math.sin(this.legs.phase) * 0.06 : 0;
    }

    if (health < this.health) this.flash = FLASH_MS;
    this.health = health;
    this.flash = Math.max(0, this.flash - elapsed);
    const tint = colorOf(player.tintText);
    this.colors.tint = this.ring.tint = tint;
    const tinted = player.tintText !== "" && boxed === 0;
    this.colors.visible = tinted && fromAbove;
    this.ring.visible = tinted && !fromAbove;
    // A hand on a claw is one hand too many.
    this.hand.visible = fromAbove || !this.thing.visible;
    this.face.tint = this.flash > 0 ? 0xff6b6b : painted ? 0xff9de6 : paler(paler(tint));

    this.shieldAge += elapsed;
    this.shield.visible = player.protected !== 0 || player.root !== 0;
    this.shield.tint = player.root ? 0xffd23f : 0xffffff;
    this.shield.alpha = 0.55 + 0.45 * Math.sin(this.shieldAge / 110);
    this.crown.visible = crowned !== 0;
    this.bar.visible = health < maxHealth && boxed === 0 && !this.isSelf; // the HUD has theirs
    this.barFill.scale.x = Math.min(1, health / maxHealth);
    if (this.name.text !== player.name) this.name.text = player.name;
    this.name.visible = boxed === 0;
    this.name.y = -RADIUS - (crowned ? 34 : 8) - (this.bar.visible ? 14 : 0);
    if (this.label.text !== player.labelText) this.label.text = player.labelText;
    this.label.visible = boxed === 0;
    this.label.y = this.name.y - (player.name === "" ? 10 : 32);
  }

  private take(gun: number, look: string) {
    // One that looks like a gun that everybody knows is drawn like it.
    const shape = gunShape(look === "" ? gun : (gunSprites[look] ?? 0));
    this.held = { kind: gun, look, shape };
    this.gun.visible = shape !== undefined;
    this.thing.visible = shape === undefined && look !== "";
    if (this.thing.visible) this.thing.dress(look, 62);
    if (shape) this.gun.context = shape.body;
    this.frontHand.visible = shape?.front !== undefined;
    this.frontHand.x = this.gun.x + (shape?.front ?? 0);
  }

  /** The gun jumps back. */
  fire() {
    this.kick = KICK_MS;
  }
}

/** Half of a color, half white. */
function paler(color: number): number {
  return ((color & 0xfefefe) >> 1) + 0x7f7f7f;
}

function drawHand(): Graphics {
  return new Graphics().circle(0, 0, 9).fill(0xffffff).stroke({ width: 3, color: OUTLINE });
}

function drawCrown(): Graphics {
  return new Graphics()
    .poly([-22, 0, -26, -24, -12, -12, 0, -28, 12, -12, 26, -24, 22, 0])
    .fill(0xffd23f)
    .stroke({ width: 4, color: OUTLINE, join: "round" });
}
