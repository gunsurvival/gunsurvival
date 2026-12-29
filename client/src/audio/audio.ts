import type { Self } from "../game/entities";
import { type Frame, heldGun } from "../game/match";
import type { Reading } from "../game/reading";
import type { Point } from "../game/rules";
import * as sounds from "./sounds";
import { type Layer, Synth } from "./synth";

const KEY = "sound";
const VOLUME = 0.55;
// At this distance a sound is half as loud.
const HALF_AT = 420;
const FULLY_ASIDE = 900;
const TOO_QUIET = 0.03;
// A gatling, a crowd and an explosion at once are mush, and slow.
const MOST_AT_ONCE = 14;
const FORGET_MS = 90;

/** Plays what happens in the world, from where it happens. */
export class Audio {
  on = remembered();
  private output: { context: AudioContext; synth: Synth; master: GainNode } | undefined;
  private recent: number[] = [];
  private before: Self | undefined;
  private still = false;

  constructor() {
    // Browsers are silent until the player does something.
    const start = () => {
      this.output ??= createOutput();
      void this.output.context.resume();
    };
    for (const event of ["pointerdown", "keydown"]) window.addEventListener(event, start, { once: true });
  }

  toggle() {
    this.on = !this.on;
    try {
      localStorage.setItem(KEY, this.on ? "on" : "off");
    } catch {} // then it is on again next time
  }

  /** Call once per drawn frame. */
  play({ self, effects, happenings, camera, still }: Frame) {
    if (still !== this.still) this.at(still ? sounds.timeStops : sounds.timeGoesOn, camera, camera);
    this.still = still;
    for (const { kind, gun, own, ...at } of effects) {
      const from = own ? camera : at;
      if (kind === "shot") this.at(sounds.shots[gun], from, camera);
      else if (kind === "hit") this.at(sounds.hit, from, camera);
      else if (Math.random() < 0.4) this.at(sounds.ricochet, at, camera);
    }
    for (const { what, x, y } of happenings) this.at(sounds.happenings[what], { x, y }, camera);
    if (self) this.own(self, camera);
  }

  /** Something is about to happen to everybody. */
  alarm() {
    this.at(sounds.alarm, { x: 0, y: 0 }, { x: 0, y: 0 });
  }

  /** Everything stops for a new law. */
  halt() {
    this.at(sounds.halt, { x: 0, y: 0 }, { x: 0, y: 0 });
  }

  /** And everybody reads it. */
  write(reading: Reading) {
    this.at(sounds.writing(reading), { x: 0, y: 0 }, { x: 0, y: 0 });
  }

  /** For whoever did it. */
  kill() {
    this.at(sounds.kill, { x: 0, y: 0 }, { x: 0, y: 0 });
  }

  private own(self: Self, camera: Point) {
    const { before } = this;
    this.before = self;
    if (!before) return;
    if (self.health === 0 && before.health > 0) this.at(sounds.wasted, camera, camera);
    else if (self.health < before.health) this.at(sounds.ouch, camera, camera);
    if (self.health === 0 || before.health === 0) return;
    const sameGun = heldGun(self) === heldGun(before) && self.slot === before.slot;
    if (self.reloading > before.reloading) this.at(sounds.reload, camera, camera);
    if (self.reloading < before.reloading && sameGun) this.at(sounds.loaded, camera, camera);
    if (!sameGun) this.at(sounds.dry, camera, camera);
  }

  private at(layers: Layer[] | undefined, { x, y }: Point, ear: Point) {
    if (!layers || !this.on || !this.output) return;
    const { context, synth, master } = this.output;
    const near = 1 / (1 + (Math.hypot(x - ear.x, y - ear.y) / HALF_AT) ** 2);
    if (near < TOO_QUIET) return;
    const now = performance.now();
    this.recent = this.recent.filter((at) => now - at < FORGET_MS);
    if (this.recent.length >= MOST_AT_ONCE) return;
    this.recent.push(now);

    const volume = context.createGain();
    volume.gain.value = near;
    const pan = context.createStereoPanner();
    pan.pan.value = Math.max(-0.9, Math.min(0.9, (x - ear.x) / FULLY_ASIDE));
    volume.connect(pan).connect(master);
    // Never exactly the same twice, or automatic fire sounds like a machine.
    synth.play(layers, volume, 0.94 + Math.random() * 0.12);
  }
}

function createOutput() {
  const context = new AudioContext();
  const master = context.createGain();
  master.gain.value = VOLUME;
  master.connect(context.createDynamicsCompressor()).connect(context.destination);
  return { context, synth: new Synth(context), master };
}

function remembered(): boolean {
  try {
    return localStorage.getItem(KEY) !== "off";
  } catch {
    return true;
  }
}
