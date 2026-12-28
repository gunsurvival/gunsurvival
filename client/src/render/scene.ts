import { type Application, Container, Sprite } from "pixi.js";
import type { Bullet } from "../game/bullets";
import { type Beast, type Crate, type Grave, Gun, type Item, type Self, type Sign, What } from "../game/entities";
import { type Frame, heldGun } from "../game/match";
import { PLAYER_RADIUS, type Point, type Rules } from "../game/rules";
import { BeaconView } from "./beacons";
import { BeastView } from "./beast-view";
import { BugScreen } from "./bug-screen";
import { BulletView } from "./bullet-view";
import { Bushes } from "./bushes";
import { Darkness } from "./darkness";
import { Effects } from "./effects";
import { EntityLayer } from "./entity-layer";
import { createGround } from "./ground";
import { PaintedScreen, Stains } from "./paint";
import { type PlayerLook, PlayerView } from "./player-view";
import type { Textures } from "./textures";
import { CrateView, GraveView, ItemView, SignView } from "./thing-views";

// Everybody sees this much of the world at most, whatever their screen: viewX and viewY in
// server/internal/game/view.go, which sends no more than a little around it.
const VIEW = { width: 1600, height: 900 };
// Those of a deployment on a Friday: server/internal/game/mischief.go.
const ROCKET_RADIUS = 150;
const ROCKET_FALLS_MS = 1250;
// How near a grave has to be to read it.
const READABLE = 420;
// The camera glides when it changes from one player to another.
const GLIDE_MS = 160;

/** What people wrote on things: names, and inscriptions on graves. */
export type Labels = { nameOf(player: number): string; epitaph(owner: number, epitaph: number): string };

/** The world on screen, with the camera on the player's own character. */
export class Scene {
  private readonly world = new Container();
  private readonly players: EntityLayer<PlayerLook, PlayerView>;
  private readonly bullets: EntityLayer<Bullet>;
  private readonly crates: EntityLayer<Crate, CrateView>;
  private readonly graves: EntityLayer<Grave, GraveView>;
  private readonly signs: EntityLayer<Sign>;
  private readonly beacons: EntityLayer<Point & { id: number; name: string }>;
  private readonly items: EntityLayer<Item>;
  private readonly beasts: EntityLayer<Beast>;
  private readonly bushes: Bushes;
  private readonly effects = new Effects();
  private readonly stains = new Stains();
  private readonly darkness = new Darkness();
  private readonly bugScreen: BugScreen;
  private readonly paintedScreen = new PaintedScreen();
  private camera: Point | undefined;
  private shake = 0;

  constructor(
    private readonly app: Application,
    textures: Textures,
    private readonly selfId: number,
    { mapSize, rocks, bushes }: Rules,
    private readonly labels: Labels,
  ) {
    this.players = new EntityLayer(({ looks }) => new PlayerView(textures, looks === selfId));
    this.bullets = new EntityLayer(({ gun }) => new BulletView(gun));
    this.crates = new EntityLayer(() => new CrateView(textures));
    this.graves = new EntityLayer(({ owner, epitaph }) => new GraveView(textures, labels.epitaph(owner, epitaph)));
    this.signs = new EntityLayer(() => new SignView());
    this.beacons = new EntityLayer(() => new BeaconView());
    this.bugScreen = new BugScreen(textures.bug);
    this.items = new EntityLayer((item) => new ItemView(textures, item));
    this.beasts = new EntityLayer(({ kind }) => new BeastView(textures, kind));
    this.bushes = new Bushes(bushes, textures.bush);
    const rockLayer = new Container();
    for (const { x, y, radius } of rocks) {
      const rock = new Sprite({ texture: textures.rock, anchor: 0.5, position: { x, y } });
      rock.setSize(radius * 2);
      rock.rotation = x; // any angle, but the same for everyone
      rockLayer.addChild(rock);
    }
    // Drawn in this order, bottom first.
    this.world.addChild(
      createGround(mapSize, textures),
      this.stains.root,
      this.graves.root,
      this.signs.root,
      this.items.root,
      this.crates.root,
      this.bullets.root,
      this.beasts.root,
      this.players.root,
      rockLayer,
      this.bushes.root,
      this.darkness.root,
      this.effects.root,
    );
    app.stage.addChild(this.world, this.paintedScreen.root, this.bugScreen.root, this.beacons.root);
  }

  /** @param elapsed since the last frame, in milliseconds */
  draw(frame: Frame, elapsed: number) {
    const { self, player, crate, grave, item, beast, bullets, camera } = frame;
    const alive = self && self.health > 0 ? self : undefined;
    const looks = player.map((p): PlayerLook => ({ ...p, name: this.labels.nameOf(p.looks) }));
    if (alive) looks.push(lookOf(alive));
    this.players.draw(looks, elapsed);
    this.bullets.draw(bullets, elapsed);
    this.crates.draw(crate, elapsed);
    this.graves.draw(grave, elapsed);
    this.readNearest(grave, camera);
    this.signs.draw(frame.sign, elapsed);
    this.items.draw(item, elapsed);
    this.beasts.draw(beast, elapsed);
    this.show(frame);
    for (const { x, y, gun, angle } of bullets) {
      if (gun === Gun.Bazooka && Math.random() < elapsed / 22)
        this.effects.smoke({ x: x - Math.cos(angle) * 40, y: y - Math.sin(angle) * 40 });
    }
    for (const { id, x, y, painted } of looks) if (painted) this.stains.walk(id, x, y);
    this.stains.update(elapsed);
    this.effects.update(elapsed);
    this.bushes.update(alive, elapsed);

    const { width, height } = this.app.screen;
    this.paintedScreen.update(alive?.painted === 1, width, height, elapsed);
    this.bugScreen.update(alive?.bugged === 1, width, height, elapsed);
    this.moveCamera(camera, alive !== undefined, elapsed);
    const eye = this.camera ?? camera;
    this.darkness.update(frame.dark, eye, elapsed);
    const scale = this.world.scale.x;
    this.beacons.root.position.set(width / 2, height / 2);
    this.beacons.draw(
      frame.root.map(({ id, x, y }) => ({
        ...{ id, name: this.labels.nameOf(id) },
        ...{ x: (x - eye.x) * scale, y: (y - eye.y) * scale },
      })),
      elapsed,
    );
  }

  private readNearest(graves: Grave[], { x, y }: Point) {
    const far = (grave: Point) => Math.hypot(grave.x - x, grave.y - y);
    const [nearest] = graves.toSorted((a, b) => far(a) - far(b));
    for (const grave of graves) this.graves.get(grave.id)?.speak(grave === nearest && far(grave) < READABLE);
  }

  private show({ effects, happenings, camera }: Frame) {
    for (const effect of effects) {
      if (effect.kind === "shot") {
        this.effects.shot(effect, effect.angle, effect.gun);
        this.kickNearest(effect);
      } else if (effect.kind === "hit") this.effects.blood(effect, effect.angle);
      else this.effects.sparks(effect, effect.angle);
    }
    for (const happening of happenings) {
      switch (happening.what) {
        case What.Explosion: {
          this.effects.explosion(happening);
          const far = Math.hypot(happening.x - camera.x, happening.y - camera.y);
          this.shake = Math.max(this.shake, 1 - far / 1100);
          break;
        }
        case What.Rustle:
          this.bushes.rustle(happening);
          break;
        case What.Taunt:
          this.effects.puff(happening, 0x9bc53d);
          break;
        case What.CrateHit:
          this.effects.splinters(happening, 5);
          this.hitCrate(happening);
          break;
        case What.CrateBroke:
          this.effects.splinters(happening, 22);
          break;
        case What.Splat:
          this.stains.add(happening.x, happening.y, 34);
          break;
        case What.Bite:
          this.effects.blood(happening, Math.random() * 6);
          break;
        case What.Incoming:
          this.effects.target(happening, ROCKET_RADIUS, ROCKET_FALLS_MS);
          break;
        case What.Poof:
          this.effects.puff(happening, 0xd7dbe0);
          this.effects.say(happening, "go away()");
          break;
        case What.Reborn:
          this.effects.say(happening, "PHP is not dead");
          this.effects.puff(happening, 0x8f9bd0);
          break;
        case What.Borrowed:
          this.effects.say(happening, "&mut yours");
          break;
        case What.Restarted:
          this.effects.say(happening, "CrashLoopBackOff");
          break;
        case What.Bugged:
          this.effects.say(happening, "cannot reproduce");
          break;
        case What.Fixed:
          this.effects.say(happening, "works now");
          this.effects.puff(happening, 0x7bc043);
          break;
        case What.Regression:
          this.effects.say(happening, "fixed 1, added 2");
          break;
        case What.Answered:
          this.effects.say(happening, "accepted answer");
          break;
        case What.Duplicate:
          this.effects.say(happening, "closed as duplicate");
          break;
        case What.Rooted:
          this.effects.confetti(happening);
          this.effects.say(happening, "# whoami: root");
          break;
        case What.Death:
          this.effects.confetti(happening);
          break;
      }
    }
  }

  /** The gun of whoever stands at the muzzle jumps back. */
  private kickNearest({ x, y, own }: Point & { own: boolean }) {
    if (own) {
      this.players.get(this.selfId)?.fire();
      return;
    }
    this.players.each((view) => {
      if (Math.hypot(view.root.x - x, view.root.y - y) < PLAYER_RADIUS * 1.6) view.fire();
    });
  }

  private hitCrate({ x, y }: Point) {
    this.crates.each((view) => {
      if (Math.hypot(view.root.x - x, view.root.y - y) < 12) view.hit();
    });
  }

  private moveCamera(to: Point, alive: boolean, elapsed: number) {
    const { width, height } = this.app.screen;
    const at = this.camera ?? to;
    // One's own character stays in the middle, or aiming would be off.
    const near = Math.hypot(to.x - at.x, to.y - at.y) < 60;
    const part = alive && near ? 1 : 1 - Math.exp(-elapsed / GLIDE_MS);
    this.camera = { x: at.x + (to.x - at.x) * part, y: at.y + (to.y - at.y) * part };
    this.shake = Math.max(0, this.shake - elapsed / 450);
    const jolt = this.shake ** 2 * 26;
    this.world.pivot.set(this.camera.x, this.camera.y);
    this.world.scale.set(Math.max(width / VIEW.width, height / VIEW.height));
    this.world.position.set(width / 2 + (Math.random() - 0.5) * jolt, height / 2 + (Math.random() - 0.5) * jolt);
  }
}

/** The player themselves, drawn like the others. Their name they know. */
function lookOf(self: Self): PlayerLook {
  return { ...self, gun: heldGun(self), looks: self.id, name: "" };
}
