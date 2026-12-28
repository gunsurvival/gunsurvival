import { Application } from "pixi.js";
import { Match } from "./game/match";
import { Rules } from "./game/rules";
import rulesUrl from "./game/rules.wasm?url";
import { trackControls } from "./input/controls";
import { join, play } from "./net/join";
import { openTransport } from "./net/open-transport";
import { Scene } from "./render/scene";
import { loadTextures } from "./render/textures";

const app = new Application();
const [textures, rulesModule] = await Promise.all([
  loadTextures(),
  WebAssembly.compileStreaming(fetch(rulesUrl)),
  app.init({ resizeTo: window, background: "#10231c", antialias: true }),
]);
document.body.prepend(app.canvas);
const controls = trackControls(app.canvas);
await join(
  openTransport(new URL(location.href), import.meta.env.DEV),
  (connection, welcome) => {
    const rules = new Rules(rulesModule, welcome.mapSeed);
    const match = new Match(connection, rules);
    const scene = new Scene(app, textures, match.selfId, rules, { nameOf: String, epitaph: String });
    app.ticker.add(({ deltaMS }) => {
      const frame = match.frame(performance.now(), controls);
      connection.sendInputs(frame.inputs, frame.saw);
      scene.draw(frame, deltaMS);
      Object.assign(window, { frame });
    });
    play(connection, "x");
    return { onSnapshot: (s) => match.receive(s, performance.now()), onRoster() {}, onObituary() {} };
  },
  () => {},
);
