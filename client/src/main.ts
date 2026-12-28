import { Application } from "pixi.js";
import { type Frame, Match } from "./game/match";
import { Rules } from "./game/rules";
import rulesUrl from "./game/rules.wasm?url";
import { trackControls } from "./input/controls";
import { join } from "./net/join";
import { openTransport } from "./net/open-transport";
import { Scene } from "./render/scene";
import { loadTextures } from "./render/textures";

const status = document.querySelector<HTMLElement>("#status");
if (!status) throw new Error("index.html has no #status");

const app = new Application();
const [textures, rulesModule] = await Promise.all([
  loadTextures(),
  WebAssembly.compileStreaming(fetch(rulesUrl)),
  app.init({ resizeTo: window, background: "#10231c", antialias: true }),
]);
document.body.prepend(app.canvas);

const controls = trackControls(app.canvas);

try {
  await join(openTransport(new URL(location.href), import.meta.env.DEV), {
    onJoin(connection, welcome) {
      const rules = new Rules(rulesModule, welcome.mapSeed);
      const match = new Match(connection, rules);
      const scene = new Scene(app, textures, match.selfId, rules);
      app.ticker.add(({ deltaMS }) => {
        const frame = match.frame(performance.now(), controls);
        connection.sendInputs(frame.inputs, frame.saw);
        scene.draw(frame, deltaMS);
        status.textContent = describe(frame);
      });
      return (snapshot) => match.receive(snapshot, performance.now());
    },
    onClose() {
      app.ticker.stop();
      status.textContent = "Disconnected. Reload the page to rejoin.";
    },
  });
} catch (error) {
  console.warn(error);
  status.textContent = "Cannot reach the server. Reload the page to try again.";
}

/** Stands in for the HUD until that is designed. */
function describe({ self }: Frame): string {
  if (!self) return "Joining…";
  if (self.health === 0) return "You died. Back in a moment…";
  const ammo = self.reloading ? "reloading" : `ammo ${self.ammo}`;
  return `Health ${self.health} · ${ammo}${self.protected ? " · protected" : ""}`;
}
