import { expect, test } from "bun:test";
import { Timeline } from "./timeline";

const TICK_MS = 1000 / 60;

/** A player walking one unit per tick, with a snapshot every other tick that takes `latency` ms. */
function play(latency: (snapshot: number) => number | undefined, seconds = 10) {
  const timeline = new Timeline(60);
  const arrivals: { tick: number; at: number }[] = [];
  for (let i = 0; i < seconds * 30; i++) {
    const delay = latency(i);
    if (delay !== undefined) arrivals.push({ tick: i * 2, at: i * 2 * TICK_MS + delay });
  }
  arrivals.sort((a, b) => a.at - b.at);

  const shown: { now: number; x: number }[] = [];
  for (let now = 0; now < seconds * 1000; now += TICK_MS) {
    while (arrivals[0] && arrivals[0].at <= now) {
      const { tick, at } = arrivals.shift() ?? { tick: 0, at: 0 };
      timeline.push({ tick, players: [{ id: 1, x: tick, y: 0, aim: 0 }] }, at);
    }
    const x = timeline.sample(now)[0]?.x;
    if (x !== undefined && now > 5000) shown.push({ now, x });
  }
  const steps = shown.slice(1).map((s, i) => s.x - (shown[i]?.x ?? 0));
  const last = shown.at(-1) ?? { now: 0, x: 0 };
  return { steps, lateMs: last.now - last.x * TICK_MS };
}

test("is smooth and only a snapshot late on a steady network", () => {
  const { steps, lateMs } = play(() => 20);
  expect(Math.min(...steps)).toBeGreaterThan(0.85);
  expect(Math.max(...steps)).toBeLessThan(1.15);
  expect(lateMs).toBeLessThan(20 + 2.5 * TICK_MS);
});

test("waits longer when every tenth snapshot is lost, and stays smooth", () => {
  const { steps, lateMs } = play((i) => (i % 10 === 5 ? undefined : 20));
  expect(Math.min(...steps)).toBeGreaterThan(0.85);
  expect(Math.max(...steps)).toBeLessThan(1.15);
  expect(lateMs).toBeGreaterThan(20 + 3 * TICK_MS);
});

test("ignores a snapshot that a newer one overtook", () => {
  const { steps } = play((i) => (i % 7 === 3 ? 70 : 20));
  expect(Math.min(...steps)).toBeGreaterThan(0.85);
});

test("turns the short way across ±π", () => {
  const timeline = new Timeline(60);
  const pose = (aim: number) => [{ id: 1, x: 0, y: 0, aim }];
  timeline.push({ tick: 0, players: pose(3) }, 0);
  timeline.push({ tick: 2, players: pose(-3) }, 2 * TICK_MS);
  expect(Math.abs(timeline.sample(3 * TICK_MS)[0]?.aim ?? 0)).toBeCloseTo(Math.PI);
});
