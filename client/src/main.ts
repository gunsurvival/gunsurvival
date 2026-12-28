import { Application } from "pixi.js";
import { trackControls } from "./controls";
import { connect, type Input } from "./net";
import { Scene } from "./scene";
import { Timeline } from "./timeline";

const app = new Application();
await app.init({ resizeTo: window, background: "#10231c", antialias: true });
document.body.prepend(app.canvas);

const status = document.querySelector<HTMLElement>("#status");
if (!status) throw new Error("index.html has no #status");
const readInput = trackControls();
let timeline: Timeline | undefined;
let sent: Input | undefined;

const connection = connect({
  onWelcome({ playerId, tickRate, worldWidth, worldHeight }) {
    status.textContent = "WASD to move, mouse to aim";
    const scene = new Scene(app, playerId, worldWidth, worldHeight);
    const playback = new Timeline(tickRate);
    timeline = playback;
    app.ticker.add(() => scene.draw(playback.sample(performance.now())));
  },
  onSnapshot(snapshot) {
    timeline?.push(snapshot, performance.now());
    // One input per tick is all the server can use; skip it when nothing changed.
    const input = readInput();
    if (sent?.moveX === input.moveX && sent.moveY === input.moveY && sent.aim === input.aim) return;
    connection.sendInput(input);
    sent = input;
  },
  onClose() {
    status.textContent = "Disconnected. Reload the page to rejoin.";
  },
});
