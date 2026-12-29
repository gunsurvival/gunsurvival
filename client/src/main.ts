import { Application } from "pixi.js";
import { Audio } from "./audio/audio";
import { Laws, PullRequestState } from "./game/laws";
import { Match } from "./game/match";
import { People } from "./game/people";
import { readingOf } from "./game/reading";
import { Rules } from "./game/rules";
import rulesUrl from "./game/rules.wasm?url";
import { trackControls, turned } from "./input/controls";
import { join, play, propose, say } from "./net/join";
import { askHealth, openTransport } from "./net/open-transport";
import { Scene } from "./render/scene";
import { loadTextures } from "./render/textures";
import { CHAT_SECONDS } from "./ui/chat";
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
    (connection, { mapSeed, tuning, rulebook, words, lawCost, plays }) => {
      const rules = new Rules(rulesModule, mapSeed);
      const laws = new Laws(rules, tuning);
      if (rulebook) laws.update(rulebook);
      if (words) laws.learn(words.words);
      const match = new Match(connection, rules, laws);
      const onTurnedScreen = turned(controls, (angle) => laws.toWorld(angle));
      const scene = new Scene(app, textures, match.selfId, rules, laws, {
        nameOf: (id) => people.nameOf(id),
        epitaph: (owner, index) => `${people.nameOf(owner)}\n${epitaph(index)}`,
      });
      const screen = new Ui({
        ...{ selfId: match.selfId, people, rules, laws, lawCost, sound: audio },
        onPlay: (name) => play(connection, name),
        onPropose: (text) => propose(connection, text),
        onSay: (text) => say(connection, text),
      });
      ui = screen;
      document.body.append(screen.root);
      screen.start(plays);

      app.ticker.add(({ deltaMS }) => {
        const frame = match.frame(performance.now(), isTurned(laws.screen) ? onTurnedScreen : controls);
        connection.sendInputs(frame.inputs, frame.saw);
        scene.draw(frame, deltaMS);
        screen.draw(frame, connection.roundTrip);
        audio.play(frame);
      });
      let announced = 0; // the wish that the world stands still for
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
        onRulebook(book) {
          laws.update(book);
          screen.showLaws();
        },
        onStatus({ law, text }) {
          laws.status.set(law, text);
          screen.showStatus();
        },
        onWords: (fresh) => laws.learn(fresh),
        onTalk({ player, beast, text, seconds }) {
          if (player || beast) scene.say(player, beast, text, seconds);
          else screen.notice(text);
        },
        onChat({ player, text }) {
          screen.hear(player, text);
          scene.say(player, 0, text, CHAT_SECONDS);
        },
        onPullRequest(request) {
          screen.follow(request);
          if (request.state === PullRequestState.Enacting) {
            announced = request.id;
            audio.halt();
          } else if (request.id === announced) {
            announced = 0; // if it comes again, it is only repaired
            const law = laws.list.find(({ name }) => name === request.law);
            if (law) audio.write(readingOf(law, request.halted));
          }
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
  document.body.append(noServer(joined, askHealth));
}

function isTurned({ turn, flip }: Laws["screen"]) {
  return turn !== 0 || flip;
}
