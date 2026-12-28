import { type Application, Container } from "pixi.js";
import type { Rules } from "../game/move";
import type { Pose } from "../game/timeline";
import { EntityLayer } from "./entity-layer";
import { createGround } from "./ground";
import { PlayerView } from "./player-view";
import type { Textures } from "./textures";

/** The world on screen, with the camera on the player's own character. */
export class Scene {
  private readonly world = new Container();
  private readonly players: EntityLayer<Pose>;

  constructor(
    private readonly app: Application,
    textures: Textures,
    private readonly selfId: number,
    rules: Rules,
  ) {
    this.players = new EntityLayer(
      ({ id }) => new PlayerView(id === selfId ? textures.self : textures.enemy, textures.ak47, rules.playerRadius),
    );
    // Drawn in this order, bottom first.
    this.world.addChild(createGround(rules.worldWidth, rules.worldHeight, textures.litter), this.players.root);
    app.stage.addChild(this.world);
  }

  draw(players: Pose[]) {
    this.players.draw(players);
    const self = players.find((p) => p.id === this.selfId);
    if (self) this.world.pivot.set(self.x, self.y);
    this.world.position.set(this.app.screen.width / 2, this.app.screen.height / 2);
  }
}
