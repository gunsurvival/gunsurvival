import { expect, test } from "bun:test";
import { join } from "node:path";
import snapshots from "../../../server/internal/protocol/testdata/snapshots.json";
import { quantize } from "../game/move";
import { encodeInputs, SnapshotDecoder } from "./wire";

const bytes = (base64: string) => Uint8Array.from(Buffer.from(base64, "base64"));

test("decodes the server's snapshots", () => {
  const decoder = new SnapshotDecoder();
  for (const { name, tick, input_seq, players, bytes: data } of snapshots) {
    const expected = players.map((p) => ({
      id: p.ID,
      x: p.X / 16,
      y: p.Y / 16,
      aim: (p.Aim / 4096) * 2 * Math.PI,
    }));
    expect({ name, ...decoder.decode(bytes(data)) }).toEqual({ name, tick, inputSeq: input_seq, players: expected });
    expect(decoder.ack).toBe(tick);
  }
});

test("skips a snapshot that builds on a lost one", () => {
  const decoder = new SnapshotDecoder();
  const [first, second] = snapshots;
  if (!first || !second) throw new Error("no fixtures");
  expect(decoder.decode(bytes(second.bytes))).toBeUndefined();
  expect(decoder.ack).toBe(0);
  expect(decoder.decode(bytes(first.bytes))?.tick).toBe(first.tick);
});

test("every cut-off snapshot is an error, not garbage", () => {
  const data = bytes(snapshots[0]?.bytes ?? "");
  for (let length = 0; length < data.length; length++) {
    expect(() => new SnapshotDecoder().decode(data.slice(0, length))).toThrow(RangeError);
  }
});

const right = quantize({ moveX: 1, moveY: 0, aim: 0 });
const diagonal = quantize({ moveX: -Math.SQRT1_2, moveY: Math.SQRT1_2, aim: -1.234 });
const inputCases = [
  { name: "nothing yet", ack: 0, inputs: [] },
  { name: "one", ack: 0, inputs: [{ seq: 1, ...right }] },
  { name: "repeats", ack: 123_456, inputs: [7, 8, 9].map((seq) => ({ seq, ...right })) },
  {
    name: "changes",
    ack: 1000,
    inputs: [
      { seq: 4_000_000_000, ...right },
      { seq: 4_000_000_001, ...right },
      { seq: 4_000_000_002, ...diagonal },
      { seq: 4_000_000_003, ...diagonal },
      { seq: 4_000_000_004, ...quantize({ moveX: 0, moveY: -1, aim: 100 }) },
    ],
  },
  {
    name: "full",
    ack: 5,
    inputs: Array.from({ length: 15 }, (_, i) => ({ seq: i + 1, ...(i % 2 ? right : diagonal) })),
  },
].map((c) => ({ ...c, bytes: Buffer.from(encodeInputs(c.ack, c.inputs)).toString("base64") }));

// The server's TestDecodesInputsFromClient reads this file. After changing the format on
// purpose, run make fixtures and change server/internal/protocol/input.go to match.
test("inputs match the fixture", async () => {
  const file = Bun.file(join(import.meta.dir, "../../../server/internal/protocol/testdata/inputs.json"));
  if (process.env.UPDATE_FIXTURES) await file.write(`${JSON.stringify(inputCases, undefined, 2)}\n`);
  expect(await file.json()).toEqual(inputCases);
});
