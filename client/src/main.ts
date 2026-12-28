import { Application } from "pixi.js";
import { Audio } from "./audio/audio";
import { Match } from "./game/match";
import { People } from "./game/people";
import { Rules } from "./game/rules";
import rulesUrl from "./game/rules.wasm?url";
import { trackControls } from "./input/controls";
import { join, play } from "./net/join";
import { openTransport } from "./net/open-transport";
import { Scene } from "./render/scene";
import { loadTextures } from "./render/textures";
import { noServer } from "./ui/no-server";
import { Ui } from "./ui/ui";
import { epitaph } from "./ui/words";

const app = new Application();
const [textures, rulesModule] = await Promise.all([
  loadTextures(),
  WebAssembly.compileStreaming(fetch(rulesUrl)),
  // Pixi draws names with them, and does not wait.
  document.fonts.load("700 18px 'Baloo 2'"),
  document.fonts.load("24px Bungee"),
  app.init({
    resizeTo: window,
    background: "#10231c",
    antialias: true,
    autoDensity: true,
    resolution: devicePixelRatio,
  }),
]);
document.body.prepend(app.canvas);

const controls = trackControls(app.canvas);
const people = new People();
const audio = new Audio();
let ui: Ui | undefined;

try {
  await join(
    openTransport(new URL(location.href), import.meta.env.DEV),
    (connection, { mapSeed }) => {
      const rules = new Rules(rulesModule, mapSeed);
      const match = new Match(connection, rules);
      const scene = new Scene(app, textures, match.selfId, rules, {
        nameOf: (id) => people.nameOf(id),
        epitaph: (owner, index) => `${people.nameOf(owner)}\n${epitaph(index)}`,
      });
      const screen = new Ui({
        ...{ selfId: match.selfId, people, rules, sound: audio },
        onPlay: (name) => play(connection, name),
      });
      ui = screen;
      document.body.append(screen.root);
      screen.start();

      app.ticker.add(({ deltaMS }) => {
        const frame = match.frame(performance.now(), controls);
        connection.sendInputs(frame.inputs, frame.saw);
        scene.draw(frame, deltaMS);
        screen.draw(frame);
        audio.play(frame);
      });
      return {
        onSnapshot: (snapshot) => match.receive(snapshot, performance.now()),
        onRoster(roster) {
          people.update(roster);
          screen.showPeople();
        },
        onMischief({ kind, player }) {
          screen.warn(kind, player);
          audio.alarm();
        },
        onObituary(obituary) {
          screen.announce(obituary);
          if (obituary.killer === match.selfId && obituary.victim !== match.selfId) audio.kill();
        },
      };
    },
    () => giveUp(true),
  );
} catch (error) {
  console.warn(error);
  giveUp(false);
}

function giveUp(joined: boolean) {
  app.ticker.stop();
  ui?.root.remove();
  document.body.classList.remove("crosshair");
  document.body.append(noServer(joined));
}
