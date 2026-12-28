import { type Application, Container, Graphics } from "pixi.js";
import type { Pose } from "./timeline";

const GRID = 100;

export class Scene {
  private readonly world = new Container();
  private readonly players = new Map<number, Graphics>();

  constructor(
    private readonly app: Application,
    private readonly selfId: number,
    width: number,
    height: number,
  ) {
    const ground = new Graphics().rect(0, 0, width, height).fill(0x1d3b2f);
    for (let x = 0; x <= width; x += GRID) ground.moveTo(x, 0).lineTo(x, height);
    for (let y = 0; y <= height; y += GRID) ground.moveTo(0, y).lineTo(width, y);
    ground.stroke({ width: 2, color: 0x2a5141 });
    this.world.addChild(ground);
    app.stage.addChild(this.world);
  }

  draw(poses: Pose[]) {
    const present = new Set(poses.map((p) => p.id));
    for (const [id, view] of this.players) {
      if (present.has(id)) continue;
      view.destroy();
      this.players.delete(id);
    }
    for (const pose of poses) {
      let view = this.players.get(pose.id);
      if (!view) {
        view = drawPlayer(pose.id === this.selfId);
        this.players.set(pose.id, view);
        this.world.addChild(view);
      }
      view.position.set(pose.x, pose.y);
      view.rotation = pose.aim;
      if (pose.id === this.selfId) this.world.pivot.set(pose.x, pose.y);
    }
    this.world.position.set(this.app.screen.width / 2, this.app.screen.height / 2);
  }
}

function drawPlayer(isSelf: boolean) {
  return new Graphics()
    .rect(12, -5, 32, 10)
    .fill(0x20262b)
    .circle(0, 0, 24) // PlayerRadius in server/internal/game
    .fill(isSelf ? 0xf2c14e : 0xe4572e)
    .stroke({ width: 3, color: 0x20262b });
}
