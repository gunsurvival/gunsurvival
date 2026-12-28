import { BitWriter } from "./bits";
import { bitsOf, type Field, toRaw } from "./field";

export type Numbered<Input> = { seq: number; input: Input };

/** The most inputs one packet holds. */
export const MAX_INPUTS = 15;

/**
 * The counterpart of decodeInputs in netcode/input.go.
 *
 * @param saw the tick of the world on screen when the newest input was made
 * @param inputs in order, oldest first, with no number missing
 */
export function encodeInputs(
  fields: Field[],
  ack: number,
  saw: number,
  inputs: Numbered<Record<string, number>>[],
): Uint8Array<ArrayBuffer> {
  const w = new BitWriter();
  const newestFirst = inputs.slice(-MAX_INPUTS).reverse();
  w.number(ack);
  w.number(Math.max(0, ack - saw));
  w.number(newestFirst[0]?.seq ?? 0);
  w.bits(newestFirst.length, 4);
  let after: number[] | undefined;
  for (const { input } of newestFirst) {
    const raw = fields.map((field) => toRaw(field, input[field.name] ?? 0));
    if (after) {
      const same = raw.every((value, i) => value === after?.[i]);
      w.flag(same);
      if (same) continue;
    }
    fields.forEach((field, i) => {
      w.bits(raw[i] ?? 0, bitsOf(field));
    });
    after = raw;
  }
  return w.bytes();
}
