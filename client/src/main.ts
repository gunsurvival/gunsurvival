import { Application } from "pixi.js";
import { Match } from "./game/match";
import { trackControls } from "./input/controls";
import { join } from "./net/join";
import { openTransport } from "./net/open-transport";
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

try {
  await join(openTransport(new URL(location.href), import.meta.env.DEV), {
    onJoin(connection, rules) {
      status.textContent = "WASD to move, mouse to aim";
      const match = new Match(connection, rules);
      const scene = new Scene(app, textures, match.selfId, rules);
      app.ticker.add(() => {
        const { inputs, players } = match.frame(performance.now(), readInput);
        connection.sendInputs(inputs);
        scene.draw(players);
      });
      return (snapshot) => match.receive(snapshot, performance.now());
    },
    onClose() {
      status.textContent = "Disconnected. Reload the page to rejoin.";
    },
  });
} catch (error) {
  console.warn(error);
  status.textContent = "Cannot reach the server. Reload the page to try again.";
}
