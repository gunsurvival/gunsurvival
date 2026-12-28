import { Container, Graphics, Sprite, Text } from "pixi.js";
import { Gun, type Player } from "../game/entities";
import { CRATE_RADIUS, MAX_HEALTH, PLAYER_RADIUS as RADIUS } from "../game/rules";
import type { EntityView } from "./entity-layer";
import { Legs } from "./legs";
import { OUTLINE } from "./palette";
import type { Textures } from "./textures";

const FLASH_MS = 120;
const KICK_MS = 90;
const BAR = { width: 72, height: 8, above: RADIUS + 24 };

/** How long each gun is drawn and where along it the hand is, from 0 to 1. */
const GRIP: Record<number, { length: number; hand: number; kick: number }> = {
  [Gun.Revolver]: { length: 58, hand: 0.16, kick: 9 },
  [Gun.AK47]: { length: 108, hand: 0.34, kick: 6 },
  [Gun.Shotgun]: { length: 100, hand: 0.28, kick: 16 },
  [Gun.AWP]: { length: 136, hand: 0.32, kick: 20 },
  [Gun.Uzi]: { length: 62, hand: 0.24, kick: 5 },
  [Gun.Gatling]: { length: 118, hand: 0.2, kick: 4 },
  [Gun.Bazooka]: { length: 142, hand: 0.42, kick: 22 },
  [Gun.PaintGun]: { length: 74, hand: 0.3, kick: 5 },
};

/** Drawn as a player, but with these for the player themselves too. */
export type PlayerLook = Player & { name: string; moving?: boolean };

export class PlayerView implements EntityView<PlayerLook> {
  readonly root = new Container();
  private readonly body = new Container();
  private readonly face: Sprite;
  private readonly arm = new Container();
  private readonly gun = new Sprite();
  private readonly shield = new Graphics().circle(0, 0, RADIUS + 9).stroke({ width: 4, color: 0xffffff, alpha: 0.75 });
  private readonly crown = drawCrown();
  private readonly box: Sprite;
  private readonly legs = new Legs();
  private readonly bar = new Container();
  private readonly barFill = new Graphics().rect(0, 0, BAR.width, BAR.height).fill(0xe5484d);
  private readonly name = new Text({
    style: { fontFamily: "system-ui, sans-serif", fontSize: 18, fontWeight: "700", fill: 0xffffff },
    anchor: { x: 0.5, y: 1 },
  });
  private last: { x: number; y: number } | undefined;
  private health = 0;
  private flash = 0;
  private kick = 0;
  private shieldAge = 0;

  constructor(
    private readonly textures: Textures,
    isSelf: boolean,
  ) {
    this.gun.anchor.y = 0.45;
    this.gun.position.x = RADIUS * 1.12;
    const hand = new Graphics()
      .circle(RADIUS * 1.12, 4, 9)
      .fill(0xffffff)
      .stroke({ width: 3, color: OUTLINE });
    this.arm.addChild(this.gun, hand);
    this.face = new Sprite({ texture: isSelf ? textures.bandit : textures.cop, anchor: 0.5 });
    this.face.setSize(RADIUS * 2);
    this.body.addChild(this.arm, this.face);

    this.box = new Sprite({ texture: textures.crate, anchor: 0.5 });
    this.box.setSize(CRATE_RADIUS * 2);
    this.crown.y = -RADIUS - 4;

    const { width, height } = BAR;
    this.bar.addChild(new Graphics().roundRect(-3, -3, width + 6, height + 6, 3).fill(OUTLINE), this.barFill);
    this.bar.position.set(-width / 2, -BAR.above);
    this.name.style.stroke = { color: OUTLINE, width: 4, join: "round" };
    this.root.addChild(this.legs.root, this.body, this.box, this.shield, this.crown, this.bar, this.name);
  }

  update(player: PlayerLook, elapsed: number) {
    const { x, y, aim, health, gun, boxed, painted, crowned } = player;
    const walked = this.last ? Math.hypot(x - this.last.x, y - this.last.y) : 0;
    this.last = { x, y };
    this.root.position.set(x, y);
    this.body.rotation = aim;

    const grip = GRIP[gun];
    const texture = this.textures.guns[gun];
    this.gun.visible = grip !== undefined;
    if (grip && texture) {
      if (this.gun.texture !== texture) this.gun.texture = texture;
      this.gun.anchor.x = grip.hand;
      const scale = grip.length / texture.width;
      // Guns are drawn from the side: keep them the right way up when aiming left.
      this.gun.scale.set(scale, Math.cos(aim) < 0 ? -scale : scale);
    }
    this.kick = Math.max(0, this.kick - elapsed);
    this.arm.x = -(grip?.kick ?? 0) * (this.kick / KICK_MS);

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
    this.face.tint = this.flash > 0 ? 0xff6b6b : painted ? 0xff9de6 : 0xffffff;

    this.shieldAge += elapsed;
    this.shield.visible = player.protected !== 0;
    this.shield.alpha = 0.55 + 0.45 * Math.sin(this.shieldAge / 110);
    this.crown.visible = crowned !== 0;
    this.bar.visible = health < MAX_HEALTH && boxed === 0;
    this.barFill.scale.x = health / MAX_HEALTH;
    if (this.name.text !== player.name) this.name.text = player.name;
    this.name.visible = boxed === 0;
    this.name.y = -RADIUS - (crowned ? 34 : 8) - (this.bar.visible ? 14 : 0);
  }

  /** The gun jumps back. */
  fire() {
    this.kick = KICK_MS;
  }
}

function drawCrown(): Graphics {
  return new Graphics()
    .poly([-22, 0, -26, -24, -12, -12, 0, -28, 12, -12, 26, -24, 22, 0])
    .fill(0xffd23f)
    .stroke({ width: 4, color: OUTLINE, join: "round" });
}
