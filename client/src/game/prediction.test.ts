import { expect, test } from "bun:test";
import { Prediction } from "./prediction";

// 10 ticks per second and 10 units per tick.
const rules = { tickRate: 10, worldWidth: 1000, worldHeight: 1000, playerSpeed: 100, playerRadius: 10 };
const right = () => ({ moveX: 1, moveY: 0, aim: 0 });

test("moves without waiting for the server", () => {
  const prediction = new Prediction(rules, { x: 100, y: 100 }, 0);
  expect(prediction.advance(0, right).map((i) => i.seq)).toEqual([1]);
  expect(prediction.position(50).x).toBeCloseTo(105);
});

test("a correct prediction does not move when the server confirms it", () => {
  const prediction = new Prediction(rules, { x: 100, y: 100 }, 0);
  prediction.advance(100, right);
  prediction.advance(200, right);
  const before = prediction.position(250);
  prediction.reconcile({ x: 110, y: 100 }, 1, 250);
  expect(prediction.position(250)).toEqual(before);
  prediction.reconcile({ x: 130, y: 100 }, 3, 250);
  expect(prediction.position(250)).toEqual(before);
});

test("slides to where the server put the player, with unconfirmed inputs replayed", () => {
  const prediction = new Prediction(rules, { x: 100, y: 100 }, 0);
  prediction.advance(100, right);
  prediction.reconcile({ x: 90, y: 100 }, 1, 200);
  expect(prediction.position(200).x).toBeCloseTo(120);
  expect(prediction.position(220).x).toBeLessThan(115);
  expect(prediction.position(500).x).toBeCloseTo(100, 1);
});

test("jumps when the server moved the player far away", () => {
  const prediction = new Prediction(rules, { x: 100, y: 100 }, 0);
  prediction.advance(100, right);
  prediction.reconcile({ x: 700, y: 100 }, 2, 200);
  expect(prediction.position(200).x).toBeCloseTo(700, -1);
});

test("drops the ticks missed while the tab was hidden", () => {
  const prediction = new Prediction(rules, { x: 100, y: 100 }, 0);
  prediction.advance(0, right);
  expect(prediction.advance(60_000, right).length).toBeLessThanOrEqual(3);
});
