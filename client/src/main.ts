import { Application } from "pixi.js";
import { Match } from "./game/match";
import { trackControls } from "./input/controls";
import { type Connection, connect } from "./net/connection";
import { networkProfiles } from "./net/simulated-link";
import { simulateNetwork } from "./net/simulated-transport";
import type { OpenTransport } from "./net/transport";
import { webSocket } from "./net/websocket";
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

let connection: Connection | undefined;
try {
  connection = await connect(withSimulatedNetwork(webSocket(url)), {
    onWelcome(welcome) {
      status.textContent = "WASD to move, mouse to aim";
      const match = new Match(welcome.playerId, welcome);
      const scene = new Scene(app, textures, welcome.playerId, welcome);
      app.ticker.add(() => {
        const { inputs, players } = match.frame(performance.now(), readInput);
        connection?.sendInputs(inputs);
        scene.draw(players);
      });
      return (snapshot) => match.receive(snapshot, performance.now());
    },
    onClose() {
      status.textContent = "Disconnected. Reload the page to rejoin.";
    },
  });
} catch {
  status.textContent = "Cannot reach the server. Reload the page to try again.";
}

/** In development, ?net=bad plays on a simulated bad network; &link=stream makes it TCP instead of QUIC. */
function withSimulatedNetwork(open: OpenTransport): OpenTransport {
  if (!import.meta.env.DEV) return open;
  const query = new URLSearchParams(location.search);
  const profile = Object.entries(networkProfiles).find(([name]) => name === query.get("net"))?.[1];
  return profile ? simulateNetwork(open, profile, query.get("link") === "stream" ? "stream" : "datagram") : open;
}
