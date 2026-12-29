import type { Entity, Field, Kind } from "./field";
import { encodeInputs, MAX_INPUTS, type Numbered } from "./input";
import { type Snapshot, SnapshotDecoder } from "./snapshot";
import type { OpenTransport, Transport } from "./transport";

const PROTOCOL_VERSION = 3;

// How often a packet repeats an input that the server may have missed: enough for a
// burst of losses. A quarter of a second later the server would drop it anyway.
const REPEATS = 8;

// For how many inputs to remember when they left: over four seconds at 60 per second.
const REMEMBERED = 256;
// How much one more measurement counts.
const SMOOTH = 0.1;

/** The first message on every connection: hello in netcode/session.go. */
type Hello = {
  version: number;
  player: number;
  ticket?: string;
  tick_rate?: number;
  snapshot_every?: number;
  input?: Field[];
  entities?: Kind[];
};

export type Handlers<Entities extends Record<string, Entity>> = {
  /** The first one is what the game's Join returned. */
  onMessage(data: Uint8Array): void;
  /** Only in a game in real time. Snapshots can be missing, but never come in the wrong order. */
  onSnapshot?(snapshot: Snapshot<Entities>): void;
  onClose(): void;
};

export class Connection {
  readonly player: number;
  /** Gives the seat back to who connects with it, once, for as long as the game waits. "" if it does not. */
  readonly ticket: string;
  /** 0 in a turn-based game. */
  readonly tickRate: number;
  readonly inputFields: Field[];
  readonly kinds: Kind[];
  /**
   * How long a packet takes to the server and back, in milliseconds, without the time it waits there.
   * undefined until the first one is back.
   */
  roundTrip: number | undefined;
  private recent: Numbered<Record<string, number>>[] = [];
  private readonly left: { seq: number; at: number }[] = [];

  constructor(
    hello: Hello,
    private readonly transport: Transport,
    private readonly ack: () => number,
  ) {
    this.player = hello.player;
    this.ticket = hello.ticket ?? "";
    this.tickRate = hello.tick_rate ?? 0;
    this.inputFields = hello.input ?? [];
    this.kinds = hello.entities ?? [];
  }

  /** How it is connected, for people. */
  get transportName() {
    return this.transport.name;
  }

  get traffic() {
    return this.transport.traffic;
  }

  /** Arrives for certain and in order: a move in a turn-based game, a chat line. */
  send(message: Uint8Array<ArrayBuffer>) {
    this.transport.sendMessage(message);
  }

  /**
   * @param inputs new ones, oldest first, from {@link Prediction.advance}
   * @param saw the tick on screen, from {@link Timeline.tick}, so that the server knows what the player acted on
   */
  sendInputs(inputs: Numbered<Record<string, number>>[], saw: number) {
    const newest = inputs.at(-1);
    if (!newest) return;
    this.left[newest.seq % REMEMBERED] = { seq: newest.seq, at: performance.now() };
    this.recent = this.transport.lossy ? [...this.recent, ...inputs].slice(-Math.max(REPEATS, inputs.length)) : inputs;
    this.transport.sendPacket(
      encodeInputs(this.inputFields, this.ack(), Math.round(saw), this.recent.slice(-MAX_INPUTS)),
    );
  }

  /** Runs with every snapshot. */
  measure({ heardSeq, held }: Pick<Snapshot<never>, "heardSeq" | "held">) {
    const left = this.left[heardSeq % REMEMBERED];
    if (left?.seq !== heardSeq) return;
    const took = Math.max(0, performance.now() - left.at - held);
    this.roundTrip = this.roundTrip === undefined ? took : this.roundTrip + (took - this.roundTrip) * SMOOTH;
  }

  close() {
    this.transport.close();
  }
}

/**
 * Connects to a room. `start` runs as soon as the server has said hello and returns what
 * to do with everything that follows. Rejects if there is no connection.
 *
 * Entities names the kinds the server sends and their fields.
 *
 * @param ticket of the connection that was lost
 */
export async function connect<Entities extends Record<string, Entity> = Record<string, never>>(
  open: OpenTransport,
  start: (connection: Connection) => Handlers<Entities>,
  ticket?: string,
): Promise<Connection> {
  const transport = await open(ticket);
  return new Promise((resolve, reject) => {
    let decoder: SnapshotDecoder<Entities> | undefined;
    let handlers: Handlers<Entities> | undefined;
    let connection: Connection | undefined;
    let newest = 0;
    transport.listen({
      onMessage(data) {
        if (handlers) {
          handlers.onMessage(data);
          return;
        }
        const hello: Hello = JSON.parse(new TextDecoder().decode(data));
        if (hello.version !== PROTOCOL_VERSION) {
          transport.close();
          reject(new Error("the server speaks another version: reload the page"));
          return;
        }
        decoder = new SnapshotDecoder(hello.entities ?? []);
        connection = new Connection(hello, transport, () => decoder?.ack ?? 0);
        handlers = start(connection);
        resolve(connection);
      },
      onPacket(data) {
        // A packet can overtake hello; without it there is no way to read one.
        const snapshot = decoder?.decode(data);
        if (!snapshot || snapshot.tick <= newest) return;
        newest = snapshot.tick;
        connection?.measure(snapshot);
        handlers?.onSnapshot?.(snapshot);
      },
      onClose() {
        reject(new Error("the server refused the connection"));
        handlers?.onClose();
      },
    });
  });
}
