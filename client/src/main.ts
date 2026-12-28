import { Application } from "pixi.js";
import { Match } from "./game/match";
import { trackControls } from "./input/controls";
import { connect } from "./net/connection";
import { networkProfiles } from "./net/simulated-link";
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

const url = new URL("/ws", location.href);
url.protocol = url.protocol === "https:" ? "wss:" : "ws:";

const connection = connect(
  { url, simulate: simulatedNetwork() },
  {
    onWelcome(welcome) {
      status.textContent = "WASD to move, mouse to aim";
      const match = new Match(welcome.playerId, welcome);
      const scene = new Scene(app, textures, welcome.playerId, welcome);
      app.ticker.add(() => {
        const { inputs, players } = match.frame(performance.now(), readInput);
        for (const input of inputs) connection.sendInput(input);
        scene.draw(players);
      });
      return (snapshot) => match.receive(snapshot, performance.now());
    },
    onClose() {
      status.textContent = "Disconnected. Reload the page to rejoin.";
    },
  },
);

/** In development, ?net=bad plays on a simulated bad network; &link=datagram picks QUIC over TCP. */
function simulatedNetwork() {
  if (!import.meta.env.DEV) return undefined;
  const query = new URLSearchParams(location.search);
  const profile = Object.entries(networkProfiles).find(([name]) => name === query.get("net"))?.[1];
  return profile && { profile, kind: query.get("link") === "datagram" ? ("datagram" as const) : ("stream" as const) };
}
