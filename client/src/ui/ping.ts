import { el } from "./dom";

// Shots are judged by what the shooter saw, up to 150 ms back: maxBehind in server/internal/game/player.go.
// From there on one has to aim ahead.
const FAIR_MS = 80;
const BAD_MS = 150;
const EVERY_MS = 1000; // a number that never rests is noise

/** How far away the server is. */
export class Ping {
  private readonly number = el("span");
  readonly root = el("span.ping", { hidden: true }, el("i.bars", {}, el("i"), el("i"), el("i")), this.number);
  private next = 0;

  show(ms: number | undefined, now: number) {
    if (ms === undefined || now < this.next) return;
    this.next = now + EVERY_MS;
    this.root.hidden = false;
    this.root.classList.toggle("fair", ms >= FAIR_MS && ms < BAD_MS);
    this.root.classList.toggle("bad", ms >= BAD_MS);
    this.number.textContent = `${Math.round(ms)} ms`;
  }
}
