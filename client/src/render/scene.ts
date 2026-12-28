import { type Application, Container, Sprite } from "pixi.js";
import type { Bullet } from "../game/bullets";
import type { Frame } from "../game/match";
import type { Player, Rules } from "../game/rules";
import { BulletView } from "./bullet-view";
import { Effects } from "./effects";
import { EntityLayer } from "./entity-layer";
import { createGround } from "./ground";
import { PlayerView } from "./player-view";
import type { Textures } from "./textures";

/** The world on screen, with the camera on the player's own character. */
export class Scene {
  private readonly world = new Container();
  private readonly players: EntityLayer<Player>;
  private readonly bullets: EntityLayer<Bullet>;
  private readonly effects = new Effects();

  constructor(
    private readonly app: Application,
    textures: Textures,
    selfId: number,
    { mapSize, rocks }: Rules,
  ) {
    this.players = new EntityLayer(
      ({ id }) => new PlayerView(id === selfId ? textures.self : textures.enemy, textures.revolver),
    );
    this.bullets = new EntityLayer(() => new BulletView(textures.bullet));
    const rockLayer = new Container();
    for (const { x, y, radius } of rocks) {
      const rock = new Sprite({ texture: textures.rock, anchor: 0.5, position: { x, y } });
      rock.setSize(radius * 2);
      rock.rotation = x; // any angle, but the same for everyone
      rockLayer.addChild(rock);
    }
    // Drawn in this order, bottom first.
    this.world.addChild(
      createGround(mapSize, mapSize, textures.litter),
      this.bullets.root,
      this.players.root,
      rockLayer,
      this.effects.root,
    );
    app.stage.addChild(this.world);
  }

  /** @param elapsed since the last frame, in milliseconds */
  draw({ self, players, bullets, effects }: Frame, elapsed: number) {
    this.players.draw(players, elapsed);
    this.bullets.draw(bullets, elapsed);
    for (const effect of effects) this.effects.add(effect);
    this.effects.update(elapsed);
    if (self) this.world.pivot.set(self.x, self.y);
    this.world.position.set(this.app.screen.width / 2, this.app.screen.height / 2);
  }
}
