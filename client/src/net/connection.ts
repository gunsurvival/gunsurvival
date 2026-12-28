import { create, fromBinary, toBinary } from "@bufbuild/protobuf";
import type { NumberedInput } from "../game/prediction";
import {
  ClientMessageSchema,
  InputSchema,
  ServerMessageSchema,
  type Snapshot,
  type Welcome,
} from "../gen/gunsurvival/v1/game_pb";
import { type LinkKind, type NetworkProfile, SimulatedLink } from "./simulated-link";

type Handlers = {
  /** Returns what to do with every snapshot that follows. */
  onWelcome(welcome: Welcome): (snapshot: Snapshot) => void;
  onClose(): void;
};

type Options = {
  url: URL;
  /** Pretend the network is like this, on top of the real one. */
  simulate?: { profile: NetworkProfile; kind: LinkKind } | undefined;
};

export type Connection = ReturnType<typeof connect>;

export function connect({ url, simulate }: Options, handlers: Handlers) {
  const socket = new WebSocket(url);
  socket.binaryType = "arraybuffer";
  const traffic = { sentBytes: 0, receivedBytes: 0 };

  let deliverUp = (deliver: () => void) => deliver();
  let deliverDown = deliverUp;
  if (simulate) {
    const up = new SimulatedLink(simulate.profile, simulate.kind);
    const down = new SimulatedLink(simulate.profile, simulate.kind);
    deliverUp = (deliver) => up.send(deliver);
    deliverDown = (deliver) => down.send(deliver);
  }

  let onSnapshot: ((snapshot: Snapshot) => void) | undefined;
  const receive = (data: Uint8Array) => {
    const { payload } = fromBinary(ServerMessageSchema, data);
    if (payload.case === "welcome") onSnapshot = handlers.onWelcome(payload.value);
    else if (payload.case === "snapshot") onSnapshot?.(payload.value);
  };
  socket.onmessage = (event: MessageEvent<ArrayBuffer>) => {
    const data = new Uint8Array(event.data);
    traffic.receivedBytes += data.length;
    // The first message, Welcome, is never lost: a real client would ask again.
    if (traffic.receivedBytes === data.length) receive(data);
    else deliverDown(() => receive(data));
  };
  socket.onclose = () => handlers.onClose();

  return {
    traffic,
    sendInput(input: NumberedInput) {
      const message = create(ClientMessageSchema, {
        payload: { case: "input", value: create(InputSchema, input) },
      });
      const data = toBinary(ClientMessageSchema, message);
      traffic.sentBytes += data.length;
      deliverUp(() => {
        if (socket.readyState === WebSocket.OPEN) socket.send(data);
      });
    },
    close: () => socket.close(),
  };
}
