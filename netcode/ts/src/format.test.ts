import { expect, test } from "bun:test";
import { join } from "node:path";
import fixture from "../../testdata/snapshots.json";
import { type Entity, type Kind, round } from "./field";
import { encodeInputs } from "./input";
import { SnapshotDecoder } from "./snapshot";

const kinds: Kind[] = fixture.kinds;
const bytes = (base64: string) => Uint8Array.from(Buffer.from(base64, "base64"));

test("decodes the server's snapshots", () => {
  const decoder = new SnapshotDecoder<Record<string, Entity>>(kinds);
  for (const { name, tick, input_seq, heard_seq, held, entities, bytes: data } of fixture.cases) {
    const expected = Object.fromEntries(
      kinds.map((kind, k) => [
        kind.name,
        (entities ?? [])
          .filter((e) => e.kind === k)
          .map((e) => ({ id: e.id, ...Object.fromEntries(kind.fields.map((f, i) => [f.name, e.values[i]])) })),
      ]),
    );
    expect({ name, ...decoder.decode(bytes(data)) }).toEqual({
      ...{ name, tick, inputSeq: input_seq, heardSeq: heard_seq, held },
      entities: expected,
    });
    expect(decoder.ack).toBe(tick);
  }
});

test("skips a snapshot that builds on a lost one", () => {
  const decoder = new SnapshotDecoder(kinds);
  const [first, second] = fixture.cases;
  if (!first || !second) throw new Error("no fixtures");
  expect(decoder.decode(bytes(second.bytes))).toBeUndefined();
  expect(decoder.ack).toBe(0);
  expect(decoder.decode(bytes(first.bytes))?.tick).toBe(first.tick);
});

test("every cut-off snapshot is an error, not garbage", () => {
  const data = bytes(fixture.cases[0]?.bytes ?? "");
  for (let length = 0; length < data.length; length++) {
    expect(() => new SnapshotDecoder(kinds).decode(data.slice(0, length))).toThrow(RangeError);
  }
});

const fields = [
  { name: "move_x", min: -1, max: 1, steps: 254 },
  { name: "aim", min: 0, max: 2 * Math.PI, steps: 4096, wraps: true },
  { name: "shoot", min: 0, max: 1, steps: 1, discrete: true },
];
const right = round(fields, { move_x: 1, aim: 0, shoot: 0 });
const back = round(fields, { move_x: -Math.SQRT1_2, aim: -1.234, shoot: 1 });
const inputCases = [
  { name: "nothing yet", ack: 0, saw: 0, inputs: [] },
  { name: "one", ack: 0, saw: 0, inputs: [{ seq: 1, input: right }] },
  { name: "repeats", ack: 123_456, saw: 123_440, inputs: [7, 8, 9].map((seq) => ({ seq, input: right })) },
  {
    name: "changes",
    ack: 1000,
    saw: 1000,
    inputs: [
      { seq: 4_000_000_000, input: right },
      { seq: 4_000_000_001, input: right },
      { seq: 4_000_000_002, input: back },
      { seq: 4_000_000_003, input: back },
      { seq: 4_000_000_004, input: round(fields, { move_x: 0, aim: 100, shoot: 0 }) },
    ],
  },
  {
    name: "full",
    ack: 5,
    saw: 3,
    inputs: Array.from({ length: 15 }, (_, i) => ({ seq: i + 1, input: i % 2 ? right : back })),
  },
].map(({ name, ack, saw, inputs }) => ({
  name,
  ack,
  inputs: inputs.map(({ seq, input }, i) => ({
    seq,
    saw: Math.max(0, saw - (inputs.length - 1 - i)),
    values: [input.move_x, input.aim, input.shoot],
  })),
  bytes: Buffer.from(encodeInputs(fields, ack, saw, inputs)).toString("base64"),
}));

// The server's TestDecodesInputsFromClient reads this file. After changing the format on
// purpose, run make fixtures and change netcode/input.go to match.
test("inputs match the fixture", async () => {
  const file = Bun.file(join(import.meta.dir, "../../testdata/inputs.json"));
  const content = { fields, cases: inputCases };
  if (process.env.UPDATE_FIXTURES) await file.write(`${JSON.stringify(content, undefined, 2)}\n`);
  expect(await file.json()).toEqual(content);
});
