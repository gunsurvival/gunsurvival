import { type Application, Assets, Container, Graphics, Sprite, type Texture } from "pixi.js";
import ak47Url from "./sprites/ak47.png";
import counterTerroristUrl from "./sprites/counter-terrorist.png";
import gravel1Url from "./sprites/gravel1.png";
import gravel2Url from "./sprites/gravel2.png";
import gravel3Url from "./sprites/gravel3.png";
import leaf1Url from "./sprites/leaf1.png";
import leaf2Url from "./sprites/leaf2.png";
import leaf3Url from "./sprites/leaf3.png";
import terroristUrl from "./sprites/terrorist.png";
import type { Pose } from "./timeline";

const GRID = 100;
const LITTER_OF_EACH = 14;

type PlayerView = { root: Container; gun: Sprite };
export type Textures = Awaited<ReturnType<typeof loadTextures>>;

export async function loadTextures() {
  const load = (url: string) => Assets.load<Texture>(url);
  const [self, enemy, ak47, ...litter] = await Promise.all([
    load(terroristUrl),
    load(counterTerroristUrl),
    load(ak47Url),
    ...[gravel1Url, gravel2Url, gravel3Url, leaf1Url, leaf2Url, leaf3Url].map(load),
  ]);
  return { self, enemy, ak47, litter };
}

export class Scene {
  private readonly world = new Container();
  private readonly players = new Map<number, PlayerView>();

  constructor(
    private readonly app: Application,
    private readonly textures: Textures,
    private readonly selfId: number,
    private readonly size: { worldWidth: number; worldHeight: number; playerRadius: number },
  ) {
    this.world.addChild(this.drawGround());
    app.stage.addChild(this.world);
  }

  draw(poses: Pose[]) {
    const present = new Set(poses.map((p) => p.id));
    for (const [id, view] of this.players) {
      if (present.has(id)) continue;
      view.root.destroy({ children: true });
      this.players.delete(id);
    }
    for (const pose of poses) {
      let view = this.players.get(pose.id);
      if (!view) {
        view = this.drawPlayer(pose.id === this.selfId);
        this.players.set(pose.id, view);
        this.world.addChild(view.root);
      }
      view.root.position.set(pose.x, pose.y);
      view.root.rotation = pose.aim;
      // The gun is drawn from the side: keep it the right way up when aiming left.
      view.gun.scale.y = Math.abs(view.gun.scale.x) * (Math.cos(pose.aim) < 0 ? -1 : 1);
      if (pose.id === this.selfId) this.world.pivot.set(pose.x, pose.y);
    }
    this.world.position.set(this.app.screen.width / 2, this.app.screen.height / 2);
  }

  private drawPlayer(isSelf: boolean): PlayerView {
    const r = this.size.playerRadius;
    const gun = new Sprite({ texture: this.textures.ak47, anchor: { x: 0.25, y: 0.4 } });
    gun.position.x = r * 1.05;
    gun.scale.set((r * 2.6) / gun.texture.width);
    const hands = new Graphics()
      .circle(r * 1.15, 4, 8)
      .circle(r * 1.95, 0, 8)
      .fill(0xffffff)
      .stroke({ width: 2, color: 0x20262b });
    const head = new Sprite({ texture: isSelf ? this.textures.self : this.textures.enemy, anchor: 0.5 });
    head.setSize(r * 2);
    const root = new Container();
    root.addChild(gun, hands, head);
    return { root, gun };
  }

  private drawGround() {
    const { worldWidth: width, worldHeight: height } = this.size;
    const grid = new Graphics().rect(0, 0, width, height).fill(0x1d3b2f);
    for (let x = 0; x <= width; x += GRID) grid.moveTo(x, 0).lineTo(x, height);
    for (let y = 0; y <= height; y += GRID) grid.moveTo(0, y).lineTo(width, y);
    grid.stroke({ width: 2, color: 0x234738 });

    // Leaves and gravel show movement on the plain ground. They are only for looks,
    // so each client may place its own.
    const ground = new Container();
    ground.addChild(grid);
    for (const texture of this.textures.litter.flatMap((t) => Array<Texture>(LITTER_OF_EACH).fill(t))) {
      const piece = new Sprite({ texture, anchor: 0.5, alpha: 0.6 });
      piece.position.set(Math.random() * width, Math.random() * height);
      piece.rotation = Math.random() * Math.PI * 2;
      ground.addChild(piece);
    }
    return ground;
  }
}
