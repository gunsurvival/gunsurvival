import { expect, test } from "bun:test";
import { type LinkKind, type NetworkProfile, SimulatedLink } from "./simulated-link";

/** Sends one packet every 10 ms and returns [packet, when it arrived], in order of arrival. */
function run(profile: NetworkProfile, kind: LinkKind, packets: number) {
  let now = 0;
  let seed = 1;
  const random = () => {
    seed = (seed * 48271) % 2147483647;
    return seed / 2147483647;
  };
  const timers: { at: number; callback: () => void }[] = [];
  const link = new SimulatedLink(
    profile,
    kind,
    () => now,
    (callback, delay) => timers.push({ at: now + delay, callback }),
    random,
  );
  const arrived: [packet: number, at: number][] = [];
  for (let i = 0; i < packets; i++) {
    now = i * 10;
    link.send(() => arrived.push([i, now]));
  }
  timers.sort((a, b) => a.at - b.at);
  for (const { at, callback } of timers) {
    now = at;
    callback();
  }
  return arrived;
}

const lossy = { roundTrip: 100, jitter: 10, loss: 0.05, burst: 0.3 };

test("takes half a round trip one way", () => {
  expect(run({ roundTrip: 100, jitter: 0, loss: 0, burst: 0 }, "datagram", 2)).toEqual([
    [0, 50],
    [1, 60],
  ]);
});

test("a datagram link loses about as many packets as asked", () => {
  const lost = 1 - run(lossy, "datagram", 20_000).length / 20_000;
  expect(lost).toBeGreaterThan(0.04);
  expect(lost).toBeLessThan(0.06);
});

test("a stream delivers everything in order, late after a loss", () => {
  const arrived = run(lossy, "stream", 2000);
  expect(arrived.map(([packet]) => packet)).toEqual(Array.from({ length: 2000 }, (_, i) => i));
  const slowest = Math.max(...arrived.map(([packet, at]) => at - packet * 10));
  expect(slowest).toBeGreaterThan(175);
});
