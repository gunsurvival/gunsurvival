import { create, fromBinary, toBinary } from "@bufbuild/protobuf";
import type { Snapshot } from "@gunsurvival/netcode";
import { type Connection, connect, type OpenTransport } from "@gunsurvival/netcode/net";
import type { Entities } from "../game/entities";
import {
  ClientMessageSchema,
  type Mischief,
  type Obituary,
  type Roster,
  ServerMessageSchema,
  type Welcome,
} from "../gen/gunsurvival/v1/game_pb";

export type Handlers = {
  onSnapshot(snapshot: Snapshot<Entities>): void;
  onRoster(roster: Roster): void;
  onObituary(obituary: Obituary): void;
  onMischief(mischief: Mischief): void;
};

/** Takes a seat to watch from. Rejects if there is no connection. */
export function join(
  open: OpenTransport,
  onWelcome: (connection: Connection, welcome: Welcome) => Handlers,
  onClose: () => void,
): Promise<Connection> {
  return connect<Entities>(open, (connection) => {
    let handlers: Handlers | undefined;
    return {
      onMessage(data) {
        const { payload } = fromBinary(ServerMessageSchema, data);
        if (payload.case === "welcome") handlers = onWelcome(connection, payload.value);
        if (payload.case === "roster") handlers?.onRoster(payload.value);
        if (payload.case === "obituary") handlers?.onObituary(payload.value);
        if (payload.case === "mischief") handlers?.onMischief(payload.value);
      },
      // Snapshots can overtake the welcome.
      onSnapshot: (snapshot) => handlers?.onSnapshot(snapshot),
      onClose,
    };
  });
}

/** Enters the world. */
export function play(connection: Connection, name: string) {
  const message = create(ClientMessageSchema, { payload: { case: "play", value: { name } } });
  connection.send(toBinary(ClientMessageSchema, message));
}
