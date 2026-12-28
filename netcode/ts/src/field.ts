/** A number that an input or an entity has, and how exactly it travels: Field in netcode/field.go. */
export type Field = {
  name: string;
  min: number;
  max: number;
  steps: number;
  /** An angle: max is the same as min. */
  wraps?: boolean;
  /** Jumps from value to value. Others are blended between snapshots. */
  discrete?: boolean;
};

/** A kind of entity: player, bullet, unit. */
export type Kind = { name: string; fields: Field[] };

export type Entity = { id: number };

/** Up to this size a field is sent whole when it changes, larger ones as the difference. */
const WHOLE_BITS = 12;

export function bitsOf({ steps, wraps }: Field): number {
  return 32 - Math.clz32(wraps ? steps - 1 : steps);
}

/** How many bits the small and the large difference take, or undefined if the field is sent whole. */
export function differenceBits(field: Field): { small: number; large: number } | undefined {
  const size = bitsOf(field);
  if (size <= WHOLE_BITS) return undefined;
  return { small: Math.floor((size * 5) / 8), large: Math.floor((size * 13) / 16) };
}

export function toRaw(field: Field, value: number): number {
  const { min, max, steps, wraps } = field;
  const raw = Math.round(((value - min) * steps) / (max - min));
  if (Number.isNaN(raw)) return 0;
  return wraps ? ((raw % steps) + steps) % steps : Math.max(0, Math.min(raw, steps));
}

/** Written like fromRaw in netcode/field.go, down to the order of the operations: both must get the very same number. */
export function fromRaw({ min, max, steps }: Field, raw: number): number {
  return min + (raw * (max - min)) / steps;
}

/** Rounds values to what arrives on the other side. */
export function round<T extends Record<string, number>>(fields: Field[], values: T): T {
  const rounded: Record<string, number> = { ...values };
  for (const field of fields) rounded[field.name] = fromRaw(field, toRaw(field, values[field.name] ?? 0));
  return rounded as T;
}
