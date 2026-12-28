import { expect, test } from "bun:test";
import { Prediction } from "./prediction";

// 10 ticks per second and 10 units per tick.
const options = {
  tickRate: 10,
  step: (at: { x: number }, input: { moveX: number }) => ({ x: at.x + input.moveX * 10 }),
  round: (input: { moveX: number }) => input,
  smooth: ["x" as const],
  maxSlide: 200,
};
const right = () => ({ moveX: 1 });

test("moves without waiting for the server", () => {
  const prediction = new Prediction(options, { x: 100 }, 0);
  expect(prediction.advance(0, right).map((i) => i.seq)).toEqual([1]);
  expect(prediction.state(50).x).toBeCloseTo(105);
});

test("a correct prediction does not move when the server confirms it", () => {
  const prediction = new Prediction(options, { x: 100 }, 0);
  prediction.advance(100, right);
  prediction.advance(200, right);
  const before = prediction.state(250);
  prediction.reconcile({ x: 110 }, 1, 250);
  expect(prediction.state(250)).toEqual(before);
  prediction.reconcile({ x: 130 }, 3, 250);
  expect(prediction.state(250)).toEqual(before);
});

test("slides to where the server put the player, with unconfirmed inputs replayed", () => {
  const prediction = new Prediction(options, { x: 100 }, 0);
  prediction.advance(100, right);
  prediction.reconcile({ x: 90 }, 1, 200);
  expect(prediction.state(200).x).toBeCloseTo(120);
  expect(prediction.state(220).x).toBeLessThan(115);
  expect(prediction.state(500).x).toBeCloseTo(100, 1);
});

test("jumps when the server moved the player far away", () => {
  const prediction = new Prediction(options, { x: 100 }, 0);
  prediction.advance(100, right);
  prediction.reconcile({ x: 700 }, 2, 200);
  expect(prediction.state(200).x).toBeCloseTo(700, -1);
});

test("drops the ticks missed while the tab was hidden", () => {
  const prediction = new Prediction(options, { x: 100 }, 0);
  prediction.advance(0, right);
  expect(prediction.advance(60_000, right).length).toBeLessThanOrEqual(3);
});
