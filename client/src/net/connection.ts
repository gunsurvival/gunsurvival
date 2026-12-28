import { fromBinary } from "@bufbuild/protobuf";
import type { NumberedInput } from "../game/prediction";
import { ServerMessageSchema, type Welcome } from "../gen/gunsurvival/v1/game_pb";
import type { OpenTransport } from "./transport";
import { encodeInputs, MAX_INPUTS, type Snapshot, SnapshotDecoder } from "./wire";

// How often a packet repeats an input that the server may have missed: enough for a
// burst of losses. A quarter of a second later the server would drop it anyway.
const REPEATS = 8;

type Handlers = {
  /** Returns what to do with every snapshot that follows. */
  onWelcome(welcome: Welcome): (snapshot: Snapshot) => void;
  onClose(): void;
};

export type Connection = Awaited<ReturnType<typeof connect>>;

export async function connect(open: OpenTransport, handlers: Handlers) {
  const decoder = new SnapshotDecoder();
  let onSnapshot: ((snapshot: Snapshot) => void) | undefined;
  let recent: NumberedInput[] = [];

  const transport = await open({
    onMessage(data) {
      const { payload } = fromBinary(ServerMessageSchema, data);
      if (payload.case === "welcome") onSnapshot = handlers.onWelcome(payload.value);
    },
    onPacket(data) {
      // A packet can overtake Welcome. Without Welcome there is no use for it.
      if (!onSnapshot) return;
      const snapshot = decoder.decode(data);
      if (snapshot) onSnapshot(snapshot);
    },
    onClose: handlers.onClose,
  });

  return {
    traffic: transport.traffic,
    /** @param inputs new ones, oldest first */
    sendInputs(inputs: NumberedInput[]) {
      if (inputs.length === 0) return;
      recent = transport.lossy ? [...recent, ...inputs].slice(-Math.max(REPEATS, inputs.length)) : inputs;
      transport.sendPacket(encodeInputs(decoder.ack, recent.slice(-MAX_INPUTS)));
    },
    close: () => transport.close(),
  };
}
