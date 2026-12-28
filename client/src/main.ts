import { Application } from "pixi.js";
import { Prediction } from "./game/prediction";
import { Timeline } from "./game/timeline";
import { trackControls } from "./input/controls";
import { connect } from "./net/connection";
import { Scene } from "./render/scene";
import { loadTextures } from "./render/textures";

const status = document.querySelector<HTMLElement>("#status");
if (!status) throw new Error("index.html has no #status");

const app = new Application();
const [textures] = await Promise.all([
  loadTextures(),
  app.init({ resizeTo: window, background: "#10231c", antialias: true }),
]);
document.body.prepend(app.canvas);

const readInput = trackControls();

const connection = connect({
  onWelcome(welcome) {
    status.textContent = "WASD to move, mouse to aim";
    const { playerId, tickRate } = welcome;
    const scene = new Scene(app, textures, playerId, welcome);
    // Other players are drawn slightly in the past, your own right now.
    const others = new Timeline(tickRate);
    let self: Prediction | undefined;

    app.ticker.add(() => {
      const now = performance.now();
      const poses = others.sample(now).filter((p) => p.id !== playerId);
      if (self) {
        for (const input of self.advance(now, readInput)) connection.sendInput(input);
        poses.push({ id: playerId, ...self.position(now), aim: readInput().aim });
      }
      scene.draw(poses);
    });

    return (snapshot) => {
      const now = performance.now();
      others.push(snapshot, now);
      const own = snapshot.players.find((p) => p.id === playerId);
      if (!own) return;
      self ??= new Prediction(welcome, own, now);
      self.reconcile(own);
    };
  },
  onClose() {
    status.textContent = "Disconnected. Reload the page to rejoin.";
  },
});
