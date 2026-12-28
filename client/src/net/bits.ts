/** Packs numbers without padding, lowest bit first: bitWriter in server/internal/protocol. */
export class BitWriter {
  private readonly data: number[] = [];
  private used = 0;

  bits(value: number, count: number) {
    for (let i = 0; i < count; i++) {
      if (this.used === 0) this.data.push(0);
      const last = this.data.length - 1;
      this.data[last] = (this.data[last] ?? 0) | (((value >>> i) & 1) << this.used);
      this.used = (this.used + 1) % 8;
    }
  }

  flag(value: boolean) {
    this.bits(value ? 1 : 0, 1);
  }

  /** Small values in few bits: groups of four, each followed by whether another one comes. */
  number(value: number) {
    let rest = value;
    do {
      this.bits(rest & 15, 4);
      rest >>>= 4;
      this.flag(rest !== 0);
    } while (rest !== 0);
  }

  bytes() {
    return new Uint8Array(this.data);
  }
}

/** Reads what the server's bitWriter wrote. Throws when the data ends early. */
export class BitReader {
  private at = 0;

  constructor(private readonly data: Uint8Array) {}

  bits(count: number) {
    let value = 0;
    for (let i = 0; i < count; i++, this.at++) {
      const byte = this.data[this.at >> 3];
      if (byte === undefined) throw new RangeError("message is too short");
      value |= ((byte >> (this.at & 7)) & 1) << i;
    }
    return value >>> 0;
  }

  /** The same bits as two's complement. */
  signed(count: number) {
    const value = this.bits(count);
    return value >= 2 ** (count - 1) ? value - 2 ** count : value;
  }

  flag() {
    return this.bits(1) === 1;
  }

  number() {
    let value = 0;
    for (let shift = 0; shift < 32; shift += 4) {
      value |= this.bits(4) << shift;
      if (!this.flag()) return value >>> 0;
    }
    throw new RangeError("number is too long");
  }
}
