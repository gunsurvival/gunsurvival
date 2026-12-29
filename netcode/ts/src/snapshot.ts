import { BitReader } from "./bits";
import { bitsOf, differenceBits, type Entity, type Field, fromRaw, type Kind } from "./field";

/** One moment of the world. */
export type Snapshot<Entities extends Record<string, Entity>> = {
  tick: number;
  /** The last of the player's own inputs that this snapshot includes. */
  inputSeq: number;
  /** The last of them that has arrived. */
  heardSeq: number;
  /** How long ago that was when this was sent, in milliseconds. */
  held: number;
  /** By the name of their kind. */
  entities: { [Name in keyof Entities]: Entities[Name][] };
};

/** Whole numbers, as they are on the wire, so differences add up exactly. */
type RawEntity = { id: number; values: number[] };

/** As many snapshots as the server may still build on. */
const KEPT = 64;

/** The counterpart of snapshotEncoder in netcode/snapshot.go. */
export class SnapshotDecoder<Entities extends Record<string, Entity>> {
  private readonly received = new Map<number, RawEntity[][]>();
  /** The newest snapshot decoded, to report to the server. */
  ack = 0;

  constructor(private readonly kinds: Kind[]) {}

  /** Returns undefined for a snapshot that builds on one this client does not have. */
  decode(data: Uint8Array): Snapshot<Entities> | undefined {
    const r = new BitReader(data);
    const tick = r.number();
    const age = r.number();
    const inputSeq = r.number();
    const heardSeq = inputSeq + r.number();
    const held = r.number();
    const base = age === 0 ? [] : this.received.get(tick - age);
    if (!base) return undefined;

    const lists = this.kinds.map(({ fields }, kind) => readEntities(r, fields, base[kind] ?? []));
    this.received.set(tick, lists);
    for (const old of this.received.keys()) {
      if (this.received.size <= KEPT) break;
      this.received.delete(old);
    }
    this.ack = Math.max(this.ack, tick);

    const entities: Record<string, Entity[]> = {};
    this.kinds.forEach(({ name, fields }, kind) => {
      entities[name] = (lists[kind] ?? []).map(({ id, values }) => ({
        ...Object.fromEntries(fields.map((field, i) => [field.name, fromRaw(field, values[i] ?? 0)])),
        id,
      }));
    });
    // The server described these fields; Entities is the game's own name for the same.
    return { tick, inputSeq, heardSeq, held, entities: entities as Snapshot<Entities>["entities"] };
  }
}

function readEntities(r: BitReader, fields: Field[], base: RawEntity[]): RawEntity[] {
  const entities: RawEntity[] = [];
  for (const before of base) {
    const changed = r.flag();
    const gone = changed && r.flag();
    if (gone) continue;
    entities.push(
      changed ? { id: before.id, values: fields.map((f, i) => readValue(r, f, before.values[i] ?? 0)) } : before,
    );
  }
  const added = r.number();
  for (let i = 0; i < added; i++) entities.push({ id: r.number(), values: fields.map((f) => r.bits(bitsOf(f))) });
  return entities.sort((a, b) => a.id - b.id);
}

function readValue(r: BitReader, field: Field, before: number): number {
  if (!r.flag()) return before;
  const difference = differenceBits(field);
  if (!difference) return r.bits(bitsOf(field));
  if (!r.flag()) return before + r.signed(difference.small);
  if (!r.flag()) return before + r.signed(difference.large);
  return r.bits(bitsOf(field));
}
