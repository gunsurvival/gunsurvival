import { Container, Graphics, Sprite, type Texture } from "pixi.js";
import { MAX_HEALTH, type Player, PLAYER_RADIUS as RADIUS } from "../game/rules";
import type { EntityView } from "./entity-layer";

const FLASH_MS = 120;
const KICK_MS = 90;
const KICK_DISTANCE = 9;
const BAR = { width: 72, height: 8, above: RADIUS + 22 };

export class PlayerView implements EntityView<Player> {
  readonly root = new Container();
  private readonly body = new Container();
  private readonly face: Sprite;
  private readonly arm = new Container();
  private readonly gun: Sprite;
  private readonly shield = new Graphics().circle(0, 0, RADIUS + 8).stroke({ width: 4, color: 0xffffff, alpha: 0.7 });
  private readonly bar = new Container();
  private readonly barFill: Graphics;
  private health = 0;
  private flash = 0;
  private kick = 0;

  constructor(face: Texture, gun: Texture) {
    this.gun = new Sprite({ texture: gun, anchor: { x: 0.12, y: 0.4 } });
    this.gun.position.x = RADIUS * 1.02;
    this.gun.scale.set((RADIUS * 1.5) / gun.width);
    const hand = new Graphics()
      .circle(RADIUS * 1.15, 6, 8)
      .fill(0xffffff)
      .stroke({ width: 2, color: 0x20262b });
    this.arm.addChild(this.gun, hand);
    this.face = new Sprite({ texture: face, anchor: 0.5 });
    this.face.setSize(RADIUS * 2);
    this.body.addChild(this.arm, this.face);

    const { width, height } = BAR;
    this.barFill = new Graphics().rect(0, 0, width, height).fill(0xe5484d);
    this.bar.addChild(new Graphics().rect(-2, -2, width + 4, height + 4).fill(0x20262b), this.barFill);
    this.bar.position.set(-width / 2, -BAR.above);
    this.root.addChild(this.body, this.shield, this.bar);
  }

  update({ x, y, aim, health, protected: isProtected }: Player, elapsed: number) {
    this.root.position.set(x, y);
    this.body.rotation = aim;
    // The gun is drawn from the side: keep it the right way up when aiming left.
    this.gun.scale.y = Math.abs(this.gun.scale.x) * (Math.cos(aim) < 0 ? -1 : 1);

    if (health < this.health) this.flash = FLASH_MS;
    this.health = health;
    this.flash = Math.max(0, this.flash - elapsed);
    this.face.tint = this.flash > 0 ? 0xff6b6b : 0xffffff;

    this.kick = Math.max(0, this.kick - elapsed);
    this.arm.x = (-KICK_DISTANCE * this.kick) / KICK_MS;

    this.shield.visible = isProtected !== 0;
    this.bar.visible = health < MAX_HEALTH;
    this.barFill.scale.x = health / MAX_HEALTH;
  }
}
