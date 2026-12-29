// How the game feels on each network, measured with the real client code against
// the real server. One player walks in a circle and another shoots at them. See
// docs/architecture.md, "Measuring the network".
import { join as joinPath } from "node:path";
import {
  type LinkKind,
  type NetworkProfile,
  networkProfiles,
  simulateNetwork,
  webSocket,
} from "@gunsurvival/netcode/net";
import { Laws } from "../src/game/laws";
import { type Controls, type Frame, Match } from "../src/game/match";
import { MAX_HEALTH, PLAYER_RADIUS, Rules } from "../src/game/rules";
import { join as joinGame, play } from "../src/net/join";

const FIRST_PORT = 8790;
const WARM_UP_MS = 3000;
const MEASURE_MS = 20_000;
const FRAME_MS = 1000 / 60;
const LAP_MS = 5000; // a circle that stays in view: viewY in server/internal/game/view.go
const WALK_SPEED = 300; // PlayerSpeed in server/internal/rules
const BULLET_SPEED = 1500; // of the revolver, in the same place
const HITS_TO_KILL = 4;

type Position = { x: number; y: number };

const idle = { moveX: 0, moveY: 0, aim: 0, shoot: 0, reload: 0, swap: 0, use: 0, taunt: 0, power: 0 };

const rulesModule = await WebAssembly.compile(
  await Bun.file(joinPath(import.meta.dir, "../src/game/rules.wasm")).arrayBuffer(),
);

/** Walks in a circle. */
const circling: Controls = {
  aim: 0,
  read() {
    const angle = (performance.now() / LAP_MS) * 2 * Math.PI;
    return { ...idle, moveX: Math.cos(angle), moveY: Math.sin(angle) };
  },
};

/** Stands still and shoots at where the other will be, as far as can be told from the screen. */
class Shooter implements Controls {
  aim = 0;
  private last: (Position & { at: number }) | undefined;

  look({ self, player: [target] }: Frame, at: number) {
    const { last } = this;
    this.last = target && { x: target.x, y: target.y, at };
    if (!self || !target || !last) return;
    const [vx, vy] = [(target.x - last.x) / (at - last.at), (target.y - last.y) / (at - last.at)];
    let flight = 0;
    for (let i = 0; i < 4; i++) {
      const [x, y] = [target.x + vx * flight - self.x, target.y + vy * flight - self.y];
      this.aim = Math.atan2(y, x);
      flight = Math.max(0, Math.hypot(x, y) - 2 * PLAYER_RADIUS) / (BULLET_SPEED / 1000);
    }
  }

  read() {
    return { ...idle, aim: this.aim, shoot: 1 };
  }
}

async function join<C extends Controls>(url: URL, profile: NetworkProfile, kind: LinkKind, controls: C) {
  const ready = Promise.withResolvers<Match>();
  const connection = await joinGame(
    simulateNetwork(webSocket(url), profile, kind),
    (room, { mapSeed, tuning, rulebook }) => {
      const rules = new Rules(rulesModule, mapSeed);
      const laws = new Laws(rules, tuning);
      if (rulebook) laws.update(rulebook);
      const match = new Match(room, rules, laws);
      ready.resolve(match);
      play(room, "");
      return {
        onSnapshot: (snapshot) => match.receive(snapshot, performance.now()),
        onRoster() {},
        onObituary() {},
        onMischief() {},
        onRulebook: (book) => laws.update(book),
        onWords() {},
        onStatus() {},
        onTalk() {},
        onChat() {},
        onPullRequest() {},
      };
    },
    () => {},
  );
  const match = await ready.promise;
  return {
    id: match.selfId,
    controls,
    traffic: connection.traffic,
    close: () => connection.close(),
    frame(): Frame {
      const frame = match.frame(performance.now(), controls);
      connection.sendInputs(frame.inputs, frame.saw);
      return frame;
    },
  };
}

/** Speed on screen, frame by frame, compared with the speed the walker really has. */
class Smoothness {
  frames = 0;
  frozen = 0;
  jumps = 0;
  private last: (Position & { at: number }) | undefined;

  constructor(private readonly speed: number) {}

  add(position: Position | undefined, at: number) {
    if (!position) {
      this.last = undefined; // dead
      return;
    }
    const { last } = this;
    this.last = { ...position, at };
    if (!last) return;
    const ratio = Math.hypot(position.x - last.x, position.y - last.y) / ((this.speed * (at - last.at)) / 1000);
    this.frames++;
    if (ratio < 0.25) this.frozen++;
    if (ratio > 2) this.jumps++;
  }

  row(name: string) {
    const percent = (n: number) => `${((n / this.frames) * 100).toFixed(1)}%`;
    return { [`${name} frozen`]: percent(this.frozen), [`${name} jumps`]: percent(this.jumps) };
  }
}

async function measure(name: string, profile: NetworkProfile, kind: LinkKind, port: number) {
  // Seed 0 is a map without rocks, where everyone starts in the middle.
  const server = Bun.spawn(["../server/bin/gunsurvival", "-seed", "0", "-addr", `:${port}`], {
    stdout: "ignore",
    stderr: "ignore",
  });
  await Bun.sleep(300);
  if (server.exitCode !== null) throw new Error(`The server does not start. Is port ${port} taken?`);
  const url = new URL(`ws://localhost:${port}/ws`);
  const [walker, watcher] = await Promise.all([
    join(url, profile, kind, circling),
    join(url, profile, kind, new Shooter()),
  ]);
  const own = new Smoothness(WALK_SPEED);
  const other = new Smoothness(WALK_SPEED);
  const trail: (Position & { at: number })[] = [];
  const delays: number[] = [];
  let before: { sent: number; received: number } | undefined;
  let hitsSeen = 0;
  let hitsCounted = 0;
  let lastHealth = 0;

  const start = performance.now();
  await new Promise<void>((resolve) => {
    const timer = setInterval(() => {
      const now = performance.now();
      const { self } = walker.frame();
      const real = self && self.health > 0 ? self : undefined;
      const view = watcher.frame();
      watcher.controls.look(view, now);
      const seen = view.player.find((p) => p.id === walker.id);
      if (real) trail.push({ x: real.x, y: real.y, at: now });
      const health = seen?.health ?? 0; // who is dead is not sent
      const lost = lastHealth - health;
      lastHealth = health;
      if (now - start < WARM_UP_MS) return;
      before ??= { sent: walker.traffic.sent, received: watcher.traffic.received };
      hitsSeen += view.effects.filter((e) => e.kind === "hit").length;
      if (lost > 0) hitsCounted += (lost / MAX_HEALTH) * HITS_TO_KILL;
      own.add(real, now);
      other.add(seen, now);
      if (seen) delays.push(now - nearest(trail.slice(-150), seen).at);
      if (now - start < WARM_UP_MS + MEASURE_MS) return;
      clearInterval(timer);
      resolve();
    }, FRAME_MS);
  });
  walker.close();
  watcher.close();
  server.kill();

  delays.sort((a, b) => a - b);
  const perSecond = (bytes: number) => `${((bytes / MEASURE_MS) * (1000 / 1024)).toFixed(1)} kB/s`;
  return {
    network: name,
    link: kind,
    ...own.row("own"),
    ...other.row("other"),
    "other is late": `${Math.round(delays[Math.floor(delays.length / 2)] ?? Number.NaN)} ms`,
    "hits seen": hitsSeen,
    "hits that counted": hitsCounted,
    down: perSecond(watcher.traffic.received - (before?.received ?? 0)),
    up: perSecond(walker.traffic.sent - (before?.sent ?? 0)),
  };
}

function nearest(trail: (Position & { at: number })[], to: Position) {
  const distance = (p: Position) => Math.hypot(p.x - to.x, p.y - to.y);
  return trail.reduce((best, p) => (distance(p) < distance(best) ? p : best));
}

const runs = Object.entries(networkProfiles).flatMap(([name, profile]) =>
  (["stream", "datagram"] as const).map((kind) => ({ name, profile, kind })),
);
const rows = await Promise.all(runs.map(({ name, profile, kind }, i) => measure(name, profile, kind, FIRST_PORT + i)));
console.table([...rows.filter((r) => r.link === "stream"), ...rows.filter((r) => r.link === "datagram")]);
process.exit();
