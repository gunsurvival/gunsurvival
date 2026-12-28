// How the game feels on each network, measured with the real client code against
// the real server. One player walks in a circle and another watches. See
// docs/architecture.md, "Measuring the network".
import { Match } from "../src/game/match";
import type { Input } from "../src/game/move";
import { connect } from "../src/net/connection";
import { type LinkKind, type NetworkProfile, networkProfiles } from "../src/net/simulated-link";

const PORT = 8790;
const WARM_UP_MS = 3000;
const MEASURE_MS = 20_000;
const FRAME_MS = 1000 / 60;
const LAP_MS = 8000;

type Position = { x: number; y: number };
type Player = Awaited<ReturnType<typeof join>>;

const url = new URL(`ws://localhost:${PORT}/ws`);
const angle = () => (performance.now() / LAP_MS) * 2 * Math.PI;
const circling = (): Input => ({ moveX: Math.cos(angle()), moveY: Math.sin(angle()), aim: 0 });
const standing = (): Input => ({ moveX: 0, moveY: 0, aim: 0 });

function join(profile: NetworkProfile, kind: LinkKind, read: () => Input) {
  return new Promise<{ id: number; speed: number; frame(): Map<number, Position>; close(): void; traffic: Traffic }>(
    (resolve, reject) => {
      const connection = connect(
        { url, simulate: { profile, kind } },
        {
          onWelcome(welcome) {
            const match = new Match(welcome.playerId, welcome);
            resolve({
              id: welcome.playerId,
              speed: welcome.playerSpeed,
              traffic: connection.traffic,
              close: connection.close,
              frame() {
                const { inputs, players } = match.frame(performance.now(), read);
                for (const input of inputs) connection.sendInput(input);
                return new Map(players.map((p) => [p.id, p]));
              },
            });
            return (snapshot) => match.receive(snapshot, performance.now());
          },
          onClose: () => reject(new Error("connection closed")),
        },
      );
    },
  );
}
type Traffic = { sentBytes: number; receivedBytes: number };

/** Speed on screen, frame by frame, compared with the speed the walker really has. */
class Smoothness {
  frames = 0;
  frozen = 0;
  jumps = 0;
  private last: (Position & { at: number }) | undefined;

  constructor(private readonly speed: number) {}

  add(position: Position | undefined, at: number) {
    if (!position) return;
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

async function measure(name: string, profile: NetworkProfile, kind: LinkKind) {
  const [walker, watcher]: [Player, Player] = await Promise.all([
    join(profile, kind, circling),
    join(profile, kind, standing),
  ]);
  const own = new Smoothness(walker.speed);
  const other = new Smoothness(walker.speed);
  const trail: (Position & { at: number })[] = [];
  const delays: number[] = [];
  let before: Traffic | undefined;

  const start = performance.now();
  await new Promise<void>((resolve) => {
    const timer = setInterval(() => {
      const now = performance.now();
      const real = walker.frame().get(walker.id);
      const seen = watcher.frame().get(walker.id);
      if (real) trail.push({ ...real, at: now });
      if (now - start < WARM_UP_MS) return;
      before ??= { sentBytes: walker.traffic.sentBytes, receivedBytes: watcher.traffic.receivedBytes };
      own.add(real, now);
      other.add(seen, now);
      if (seen) delays.push(now - nearest(trail.slice(-120), seen).at);
      if (now - start < WARM_UP_MS + MEASURE_MS) return;
      clearInterval(timer);
      resolve();
    }, FRAME_MS);
  });
  walker.close();
  watcher.close();

  delays.sort((a, b) => a - b);
  const perSecond = (bytes: number) => `${((bytes / MEASURE_MS) * (1000 / 1024)).toFixed(1)} kB/s`;
  return {
    network: name,
    link: kind,
    ...own.row("own"),
    ...other.row("other"),
    "other is late": `${Math.round(delays[Math.floor(delays.length / 2)] ?? Number.NaN)} ms`,
    down: perSecond(watcher.traffic.receivedBytes - (before?.receivedBytes ?? 0)),
    up: perSecond(walker.traffic.sentBytes - (before?.sentBytes ?? 0)),
  };
}

function nearest(trail: (Position & { at: number })[], to: Position) {
  const distance = (p: Position) => Math.hypot(p.x - to.x, p.y - to.y);
  return trail.reduce((best, p) => (distance(p) < distance(best) ? p : best));
}

const server = Bun.spawn(["../server/bin/gunsurvival", "-addr", `:${PORT}`], { stdout: "ignore", stderr: "ignore" });
try {
  await Bun.sleep(300);
  const rows: Awaited<ReturnType<typeof measure>>[] = [];
  // One room for all of them, so they run at the same time; each pair only looks at itself.
  await Promise.all(
    Object.entries(networkProfiles).flatMap(([name, profile]) =>
      (["stream", "datagram"] as const).map(async (kind) => rows.push(await measure(name, profile, kind))),
    ),
  );
  const order = Object.keys(networkProfiles);
  rows.sort((a, b) => a.link.localeCompare(b.link) * -1 || order.indexOf(a.network) - order.indexOf(b.network));
  console.table(rows);
} finally {
  server.kill();
}
process.exit();
