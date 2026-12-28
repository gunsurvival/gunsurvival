import { create, fromBinary, toBinary } from "@bufbuild/protobuf";
import {
  ClientMessageSchema,
  InputSchema,
  ServerMessageSchema,
  type Snapshot,
  type Welcome,
} from "./gen/gunsurvival/v1/game_pb";

export type Input = { moveX: number; moveY: number; aim: number };

type Handlers = {
  onWelcome(welcome: Welcome): void;
  onSnapshot(snapshot: Snapshot): void;
  onClose(): void;
};

export function connect(handlers: Handlers) {
  const url = new URL("/ws", location.href);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  const socket = new WebSocket(url);
  socket.binaryType = "arraybuffer";
  socket.onmessage = (event: MessageEvent<ArrayBuffer>) => {
    const { payload } = fromBinary(ServerMessageSchema, new Uint8Array(event.data));
    if (payload.case === "welcome") handlers.onWelcome(payload.value);
    else if (payload.case === "snapshot") handlers.onSnapshot(payload.value);
  };
  socket.onclose = () => handlers.onClose();

  return {
    sendInput(input: Input) {
      if (socket.readyState !== WebSocket.OPEN) return;
      const message = create(ClientMessageSchema, {
        payload: { case: "input", value: create(InputSchema, input) },
      });
      socket.send(toBinary(ClientMessageSchema, message));
    },
  };
}
