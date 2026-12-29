import { type Application, Container } from "pixi.js";
import type { Bullet } from "../game/bullets";
import { type Crate, type Grave, Gun, type Item, type Player, type Sign, What } from "../game/entities";
import type { Laws } from "../game/laws";
import { type Frame, heldGun } from "../game/match";
import { PLAYER_RADIUS, type Point, type Rules } from "../game/rules";
import { type BeaconLook, BeaconView } from "./beacons";
import { type BeastLook, BeastView } from "./beast-view";
import { BugScreen } from "./bug-screen";
import { BulletView } from "./bullet-view";
import { Bushes } from "./bushes";
import { Darkness } from "./darkness";
import { Effects } from "./effects";
import { EntityLayer } from "./entity-layer";
import { createGround } from "./ground";
import { Lens } from "./lens";
import { LookSprite } from "./look-sprite";
import { PaintedScreen, Stains } from "./paint";
import { type PlayerLook, PlayerView } from "./player-view";
import { Speech } from "./speech";
import type { Textures } from "./textures";
import { CrateView, GraveView, ItemView, SignView } from "./thing-views";
import { colorOf, type ZoneLook, ZoneView } from "./zones";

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
const GOLD = 0xffd23f;

/** How far the camera jumps back, in units. */
const RECOIL: Record<number, number> = {
  ...{ [Gun.Revolver]: 6, [Gun.AK47]: 4, [Gun.Shotgun]: 13, [Gun.AWP]: 17 },
  ...{ [Gun.Uzi]: 2.5, [Gun.Gatling]: 3, [Gun.Bazooka]: 15, [Gun.PaintGun]: 2 },
};
const RECOIL_MS = 55;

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
  private readonly beacons: EntityLayer<BeaconLook>;
  private readonly items: EntityLayer<Item>;
  private readonly beasts: EntityLayer<BeastLook>;
  private readonly zones = new EntityLayer<ZoneLook>(() => new ZoneView());
  private readonly speech = new Speech();
  private readonly rocks: { sprite: LookSprite; radius: number; turn: number }[];
  private readonly rockLayer = new Container();
  private readonly ground: ReturnType<typeof createGround>;
  private readonly lens: Lens;
  private dressed = -1;
  private age = 0;
  private readonly bushes: Bushes;
  private readonly effects = new Effects();
  private readonly stains = new Stains();
  private readonly darkness = new Darkness();
  private readonly bugScreen: BugScreen;
  private readonly paintedScreen = new PaintedScreen();
  private camera: Point | undefined;
  private shake = 0;
  private jump: Point = { x: 0, y: 0 };

  constructor(
    private readonly app: Application,
    private readonly textures: Textures,
    private readonly selfId: number,
    rules: Rules,
    private readonly laws: Laws,
    private readonly labels: Labels,
  ) {
    const { mapSize, rocks, bushes } = rules;
    this.players = new EntityLayer(({ looks }) => new PlayerView(textures, looks === selfId));
    this.bullets = new EntityLayer(
      ({ gun }) => new BulletView(gun, laws.gun(gun)?.bullet ?? "", rules.bulletSize(gun)),
    );
    this.crates = new EntityLayer(() => new CrateView(textures, laws));
    this.graves = new EntityLayer(
      ({ owner, epitaph }) => new GraveView(textures, laws, labels.epitaph(owner, epitaph)),
    );
    this.signs = new EntityLayer(() => new SignView());
    this.beacons = new EntityLayer(() => new BeaconView());
    this.bugScreen = new BugScreen(textures.bug);
    this.items = new EntityLayer((item) => new ItemView(textures, laws, item));
    this.beasts = new EntityLayer(({ kind }) => new BeastView(textures, kind));
    this.bushes = new Bushes(bushes, textures.bush);
    this.rocks = rocks.map(({ x, y, radius }) => {
      const sprite = new LookSprite();
      sprite.position.set(x, y);
      this.rockLayer.addChild(sprite);
      return { sprite, radius, turn: x }; // any angle, but the same for everyone
    });
    this.ground = createGround(mapSize, textures);
    this.lens = new Lens(this.world);
    // Drawn in this order, bottom first.
    this.world.addChild(
      this.ground.root,
      this.zones.root,
      this.stains.root,
      this.graves.root,
      this.signs.root,
      this.items.root,
      this.crates.root,
      this.bullets.root,
      this.beasts.root,
      this.players.root,
      this.rockLayer,
      this.bushes.root,
      this.darkness.root,
      this.effects.root,
      this.speech.root,
    );
    app.stage.addChild(this.world, this.lens.root, this.paintedScreen.root, this.bugScreen.root, this.beacons.root);
  }

  /** @param elapsed since the last frame, in milliseconds */
  draw(frame: Frame, elapsed: number) {
    const { self, player, crate, grave, item, beast, bullets, camera } = frame;
    const alive = self && self.health > 0 ? self : undefined;
    if (this.dressed !== this.laws.version) this.dress();
    const looks = player.map((p) => this.lookOf(p, this.labels.nameOf(p.looks)));
    // The player themselves, drawn like the others. Their name they know.
    if (alive) looks.push(this.lookOf({ ...alive, gun: heldGun(alive), looks: alive.id }, ""));
    this.players.draw(looks, elapsed);
    this.bullets.draw(bullets, elapsed);
    this.crates.draw(crate, elapsed);
    this.graves.draw(grave, elapsed);
    this.readNearest(grave, camera);
    this.signs.draw(frame.sign, elapsed);
    this.items.draw(item, elapsed);
    const beasts = beast.map(
      (b): BeastLook => ({
        ...b,
        lookText: this.laws.word(b.look),
        labelText: this.laws.word(b.label),
        tintText: this.laws.word(b.tint),
        kindLook: this.laws.creature(b.kind),
      }),
    );
    this.beasts.draw(beasts, elapsed);
    this.zones.draw(
      frame.zone.map((z) => ({ ...z, colorText: this.laws.word(z.color), labelText: this.laws.word(z.label) })),
      elapsed,
    );
    this.speech.update(
      new Map<string, Point & { size: number }>([
        ...looks.map((p) => [`player ${p.id}`, p] as const),
        ...beast.map((b) => [`beast ${b.id}`, b] as const),
      ]),
      elapsed,
    );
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
    this.lens.update(this.laws.screen, frame.still, width, height, elapsed);
    const eye = this.camera ?? camera;
    this.darkness.update(frame.dark, eye, elapsed);
    this.beacons.root.position.set(width / 2, height / 2);
    this.beacons.draw(
      frame.beacon.map(({ id, x, y, player, label, color }) => ({
        ...{ id, name: this.laws.word(label) || this.labels.nameOf(player) },
        color: color ? colorOf(this.laws.word(color)) : GOLD,
        ...this.onScreen({ x, y }),
      })),
      elapsed,
    );
  }

  /** Somebody speaks. Exactly one of the two is not 0. */
  say(player: number, beast: number, text: string, seconds: number) {
    this.speech.say(player ? `player ${player}` : `beast ${beast}`, text, seconds * 1000);
  }

  private lookOf(p: Player, name: string): PlayerLook {
    return {
      ...p,
      name,
      lookText: this.laws.word(p.look) || this.laws.look(p.looks === this.selfId ? "self" : "player"),
      labelText: this.laws.word(p.label),
      tintText: this.laws.word(p.tint),
      gunLook: this.laws.gun(p.gun)?.held ?? "",
    };
  }

  /** Puts on what the laws want everything to look like. */
  private dress() {
    this.dressed = this.laws.version;
    const rock = this.laws.look("rock");
    for (const { sprite, radius, turn } of this.rocks) {
      sprite.dress(rock, radius * 2, this.textures.rock);
      sprite.rotation = rock === "" ? turn : 0;
    }
    this.rockLayer.visible = !this.laws.flat;
    this.bushes.dress(this.laws.look("bush"));
    this.bushes.root.visible = !this.laws.bare;
    const ground = this.laws.look("ground");
    this.ground.paint(ground === "" ? undefined : colorOf(ground));
    // These look at the laws when they are made.
    for (const layer of [this.crates, this.graves, this.items]) layer.clear();
  }

  /** Where something in the world is on the screen, from its middle. */
  private onScreen(at: Point): Point {
    const { x, y } = this.world.toGlobal(at);
    return { x: x - this.app.screen.width / 2, y: y - this.app.screen.height / 2 };
  }

  private readNearest(graves: Grave[], { x, y }: Point) {
    const far = (grave: Point) => Math.hypot(grave.x - x, grave.y - y);
    const [nearest] = graves.toSorted((a, b) => far(a) - far(b));
    for (const grave of graves) this.graves.get(grave.id)?.speak(grave === nearest && far(grave) < READABLE);
  }

  private show({ effects, happenings, camera, dark }: Frame) {
    for (const effect of effects) {
      if (effect.kind === "shot") {
        this.effects.shot(effect, effect.angle, effect.gun);
        if (dark) this.effects.light(effect, 260, 110);
        this.kickNearest(effect);
        if (effect.own) this.recoil(effect.angle, effect.gun);
      } else if (effect.kind === "hit") {
        this.effects.blood(effect, effect.angle);
        if (effect.own) this.effects.marker(effect);
      } else this.effects.sparks(effect, effect.angle);
    }
    for (const happening of happenings) {
      switch (happening.what) {
        case What.Explosion: {
          this.effects.explosion(happening);
          if (dark) this.effects.light(happening, 700, 420);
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
        case What.Smoke:
          this.effects.puff(happening, 0xd7dbe0);
          break;
        case What.Rise:
          this.effects.puff(happening, 0x8f9bd0);
          break;
        case What.Sparkle:
          this.effects.puff(happening, 0xffd23f);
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

  /** The camera jumps back with the gun. */
  private recoil(angle: number, gun: number) {
    const strength = RECOIL[gun] ?? 5;
    this.jump = { x: -Math.cos(angle) * strength, y: -Math.sin(angle) * strength };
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
    const calm = Math.exp(-elapsed / RECOIL_MS);
    this.jump = { x: this.jump.x * calm, y: this.jump.y * calm };
    this.world.pivot.set(this.camera.x + this.jump.x, this.camera.y + this.jump.y);
    const { turn, flip, zoom, wobble } = this.laws.screen;
    this.age += elapsed;
    const scale =
      Math.max(width / VIEW.width, height / VIEW.height) * zoom * (1 + 0.05 * wobble * Math.sin(this.age / 900));
    this.world.scale.set(flip ? -scale : scale, scale);
    this.world.rotation = turn + 0.14 * wobble * Math.sin(this.age / 1300);
    this.world.position.set(width / 2 + (Math.random() - 0.5) * jolt, height / 2 + (Math.random() - 0.5) * jolt);
  }
}
