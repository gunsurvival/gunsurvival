// Fills a running server with players who are not there, so that one person can try the game:
// `make bots`, or `make bots BOTS=12 URL=ws://localhost:8787/ws`. They play through the real
// client code and see only what a player sees.
import { join as joinPath } from "node:path";
import { webSocket } from "@gunsurvival/netcode/net";
import { ItemKind } from "../src/game/entities";
import { Laws } from "../src/game/laws";
import { type Controls, type Frame, Match } from "../src/game/match";
import { type Input, type Point, Rules } from "../src/game/rules";
import { join, play } from "../src/net/join";

const count = Number(process.env.BOTS ?? 7);
const url = new URL(process.env.URL ?? "ws://localhost:8787/ws");
const FRAME_MS = 1000 / 60;
const SHOOTS_WITHIN = 620;
const KEEPS_AWAY = 260;

const names = ["Khoai Lang", "Sir Aimless", "Bush Enjoyer", "Ngô Nghê", "Crate Inspector", "Daemon Whisperer", "Gà Mờ"];
const rulesModule = await WebAssembly.compile(
  await Bun.file(joinPath(import.meta.dir, "../src/game/rules.wasm")).arrayBuffer(),
);

class Bot implements Controls {
  aim = Math.random() * 6;
  private input: Omit<Input, "aim"> = { moveX: 0, moveY: 0, shoot: 0, reload: 0, swap: 0, use: 0, taunt: 0, power: 0 };
  private goal: Point | undefined;
  private bored = 0;
  private last: Point = { x: 0, y: 0 };
  private stuck = 0;
  private readonly wobble = Math.random() * 100;

  constructor(private readonly rules: Rules) {}

  read() {
    const input = { ...this.input, aim: this.aim };
    this.input.swap = this.input.taunt = this.input.use = this.input.power = 0;
    return input;
  }

  think({ self, player, beast, item, crate }: Frame, now: number) {
    if (!self || self.health === 0) return;
    const near = <T extends Point>(things: T[]) =>
      things.toSorted((a, b) => distance(a, self) - distance(b, self)).find((t) => distance(t, self) < SHOOTS_WITHIN);
    const enemy = near(player.filter((p) => !p.protected)) ?? near(beast);
    const target = enemy ?? near(crate);
    if (target) {
      // Good enough to be a danger, bad enough to be a comfort.
      const error = Math.sin(now / 370 + this.wobble) * 0.16;
      this.aim = Math.atan2(target.y - self.y, target.x - self.x) + error;
    }
    this.input.shoot = Number(target !== undefined && Math.sin(now / 900 + this.wobble) > -0.5);

    this.bored -= FRAME_MS;
    const loot = near(item.filter(({ kind }) => kind !== ItemKind.Box || Math.random() < 0.01));
    if (loot) this.goal = loot;
    else if (enemy && distance(enemy, self) < KEEPS_AWAY)
      this.goal = { x: 2 * self.x - enemy.x, y: 2 * self.y - enemy.y };
    else if (!this.goal || this.bored < 0 || distance(this.goal, self) < 40) {
      this.bored = 2500 + Math.random() * 4000;
      const bush = this.rules.bushes[Math.floor(Math.random() * this.rules.bushes.length)];
      const far = { x: Math.random() * this.rules.mapSize, y: Math.random() * this.rules.mapSize };
      this.goal = Math.random() < 0.4 && bush ? bush : far;
      if (Math.random() < 0.2) this.input.taunt = 1;
      if (self.gun1 && Math.random() < 0.5) this.input.swap = 1;
      if (Math.random() < 0.3) this.input.use = 1;
      if (Math.random() < 0.7) this.input.power = 1;
    }
    // Something is in the way: go around.
    this.stuck = distance(self, this.last) < 1 ? this.stuck + 1 : 0;
    this.last = { x: self.x, y: self.y };
    if (this.stuck > 20 && this.stuck < 200)
      this.goal = { x: self.x + 400 * Math.sin(now), y: self.y + 400 * Math.cos(now) };
    const angle = Math.atan2(this.goal.y - self.y, this.goal.x - self.x);
    const go = distance(this.goal, self) > 30 ? 1 : 0;
    this.input.moveX = Math.cos(angle) * go;
    this.input.moveY = Math.sin(angle) * go;
  }
}

for (let i = 0; i < count; i++) {
  await join(
    webSocket(url),
    (connection, { mapSeed, tuning, rulebook }) => {
      const rules = new Rules(rulesModule, mapSeed);
      const laws = new Laws(rules, tuning);
      if (rulebook) laws.update(rulebook);
      const match = new Match(connection, rules, laws);
      const bot = new Bot(rules);
      play(connection, names[i] ?? "");
      setInterval(() => {
        const now = performance.now();
        const frame = match.frame(now, bot);
        bot.think(frame, now);
        connection.sendInputs(frame.inputs, frame.saw);
      }, FRAME_MS);
      return {
        onSnapshot: (snapshot) => match.receive(snapshot, performance.now()),
        onRoster() {},
        onObituary() {},
        onMischief() {},
        onRulebook: (book) => laws.update(book),
        onWords() {},
        onTalk() {},
        onPullRequest() {},
      };
    },
    () => process.exit(),
  );
}
console.log(`${count} bots are in. Press Ctrl+C to take them out.`);

function distance(a: Point, b: Point) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}
