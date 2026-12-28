import { fromBinary } from "@bufbuild/protobuf";
import type { Snapshot } from "@gunsurvival/netcode";
import { type Connection, connect, type OpenTransport } from "@gunsurvival/netcode/net";
import type { Entities } from "../game/match";
import type { Rules } from "../game/move";
import { ServerMessageSchema } from "../gen/gunsurvival/v1/game_pb";

type Handlers = {
  /** Returns what to do with every snapshot from then on. */
  onJoin(connection: Connection, rules: Rules): (snapshot: Snapshot<Entities>) => void;
  onClose(): void;
};

/** Enters the game. Rejects if there is no connection. */
export function join(open: OpenTransport, { onJoin, onClose }: Handlers): Promise<Connection> {
  return connect<Entities>(open, (connection) => {
    let onSnapshot: ReturnType<Handlers["onJoin"]> | undefined;
    return {
      onMessage(data) {
        const { payload } = fromBinary(ServerMessageSchema, data);
        if (payload.case === "welcome")
          onSnapshot = onJoin(connection, { ...payload.value, tickRate: connection.tickRate });
      },
      // Snapshots can overtake the welcome.
      onSnapshot: (snapshot) => onSnapshot?.(snapshot),
      onClose,
    };
  });
}
