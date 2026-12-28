import { AIM_STEPS, MOVE_STEPS } from "../game/move";
import type { NumberedInput } from "../game/prediction";
import type { Pose } from "../game/timeline";
import { BitReader, BitWriter } from "./bits";

// The other half of server/internal/protocol. Shared test data holds both to the
// same bytes.

const POSITION_SCALE = 16;
const POSITION_BITS = 16;
const AIM_BITS = 12;
const TURN = 2 * Math.PI;

/** The most inputs one packet holds. */
export const MAX_INPUTS = 15;

/** @param inputs in order, oldest first, with no number missing */
export function encodeInputs(ack: number, inputs: NumberedInput[]): Uint8Array {
  const w = new BitWriter();
  const newestFirst = inputs.slice(-MAX_INPUTS).reverse();
  w.number(ack);
  w.number(newestFirst[0]?.seq ?? 0);
  w.bits(newestFirst.length, 4);
  let after: NumberedInput | undefined;
  for (const input of newestFirst) {
    if (after) {
      const same = input.moveX === after.moveX && input.moveY === after.moveY && input.aim === after.aim;
      w.flag(same);
      if (same) continue;
    }
    w.bits(Math.round(input.moveX * MOVE_STEPS), 8);
    w.bits(Math.round(input.moveY * MOVE_STEPS), 8);
    w.bits(Math.round((input.aim / TURN) * AIM_STEPS), AIM_BITS);
    after = input;
  }
  return w.bytes();
}

/** Whole numbers, as they are on the wire, so changes add up exactly. */
type RawPlayer = { id: number; x: number; y: number; aim: number };

export type Snapshot = {
  tick: number;
  /** The last of the player's own inputs that this snapshot includes. */
  inputSeq: number;
  players: Pose[];
};

/** As many snapshots as the server may still build on. */
const KEPT = 64;

export class SnapshotDecoder {
  private readonly received = new Map<number, RawPlayer[]>();
  /** The newest snapshot decoded, to report to the server. */
  ack = 0;

  /** Returns undefined for a snapshot that builds on one this client does not have. */
  decode(data: Uint8Array): Snapshot | undefined {
    const r = new BitReader(data);
    const tick = r.number();
    const age = r.number();
    const inputSeq = r.number();
    const base = age === 0 ? [] : this.received.get(tick - age);
    if (!base) return undefined;

    const players: RawPlayer[] = [];
    for (const before of base) {
      const now = readChange(r, before);
      if (now) players.push(now);
    }
    for (let left = r.number(); left > 0; left--) {
      players.push({ id: r.number(), x: r.bits(POSITION_BITS), y: r.bits(POSITION_BITS), aim: r.bits(AIM_BITS) });
    }

    this.received.set(tick, players);
    for (const old of this.received.keys()) {
      if (this.received.size <= KEPT) break;
      this.received.delete(old);
    }
    this.ack = Math.max(this.ack, tick);
    return {
      tick,
      inputSeq,
      players: players.map(({ id, x, y, aim }) => ({
        id,
        x: x / POSITION_SCALE,
        y: y / POSITION_SCALE,
        aim: (aim / AIM_STEPS) * TURN,
      })),
    };
  }
}

/** Returns undefined for a player who left. */
function readChange(r: BitReader, before: RawPlayer): RawPlayer | undefined {
  if (!r.flag()) return before;
  if (r.flag()) return undefined;
  let { x, y, aim } = before;
  const size = r.bits(2);
  if (size === 1 || size === 2) {
    const bits = size === 1 ? 9 : 12;
    x += r.signed(bits);
    y += r.signed(bits);
  } else if (size === 3) {
    x = r.bits(POSITION_BITS);
    y = r.bits(POSITION_BITS);
  }
  if (r.flag()) aim = r.bits(AIM_BITS);
  return { id: before.id, x, y, aim };
}
