import { expect, test } from "bun:test";
import { Timeline } from "./timeline";

// At 10 ticks per second a tick is 100 ms, and playback runs 300 ms late.
function play(a: { x: number; aim: number }, b: { x: number; aim: number }) {
  const timeline = new Timeline(10);
  timeline.push({ tick: 0, players: [{ id: 1, y: 0, ...a }] }, 0);
  timeline.push({ tick: 1, players: [{ id: 1, y: 0, ...b }] }, 100);
  return timeline;
}

test("blends between two snapshots", () => {
  const timeline = play({ x: 0, aim: 0 }, { x: 10, aim: 0 });
  expect(timeline.sample(350)[0]?.x).toBeCloseTo(5);
});

test("holds the last snapshot when no newer one arrived", () => {
  const timeline = play({ x: 0, aim: 0 }, { x: 10, aim: 0 });
  expect(timeline.sample(5000)[0]?.x).toBe(10);
});

test("turns the short way across ±π", () => {
  const timeline = play({ x: 0, aim: 3 }, { x: 0, aim: -3 });
  expect(Math.abs(timeline.sample(350)[0]?.aim ?? 0)).toBeCloseTo(Math.PI);
});
