import { create, fromBinary, type MessageInitShape, toBinary } from "@bufbuild/protobuf";
import type { Snapshot } from "@gunsurvival/netcode";
import {
  type Connection,
  type Handlers as ConnectionHandlers,
  connect,
  type OpenTransport,
} from "@gunsurvival/netcode/net";
import type { Entities } from "../game/entities";
import type { PullRequest, Rulebook } from "../game/laws";
import {
  type Chat,
  ClientMessageSchema,
  type Mischief,
  type Obituary,
  type Roster,
  ServerMessageSchema,
  type Status,
  type Talk,
  type Welcome,
} from "../gen/gunsurvival/v1/game_pb";

export type Handlers = {
  onSnapshot(snapshot: Snapshot<Entities>): void;
  onRoster(roster: Roster): void;
  onObituary(obituary: Obituary): void;
  onMischief(mischief: Mischief): void;
  onRulebook(book: Rulebook): void;
  onWords(words: { [number: number]: string }): void;
  onTalk(talk: Talk): void;
  onChat(chat: Chat): void;
  onPullRequest(request: PullRequest): void;
  onStatus(status: Status): void;
};

const TICKET_KEY = "ticket";

/**
 * Takes a seat to watch from, or the one that this tab had until a moment ago. Rejects if
 * there is no connection.
 */
export function join(
  open: OpenTransport,
  onWelcome: (connection: Connection, welcome: Welcome) => Handlers,
  onClose: () => void,
): Promise<Connection> {
  const start = (connection: Connection): ConnectionHandlers<Entities> => {
    storage()?.setItem(TICKET_KEY, connection.ticket);
    let handlers: Handlers | undefined;
    return {
      onMessage(data) {
        const { payload } = fromBinary(ServerMessageSchema, data);
        if (payload.case === "welcome") handlers = onWelcome(connection, payload.value);
        if (payload.case === "roster") handlers?.onRoster(payload.value);
        if (payload.case === "obituary") handlers?.onObituary(payload.value);
        if (payload.case === "mischief") handlers?.onMischief(payload.value);
        if (payload.case === "rulebook") handlers?.onRulebook(payload.value);
        if (payload.case === "words") handlers?.onWords(payload.value.words);
        if (payload.case === "talk") handlers?.onTalk(payload.value);
        if (payload.case === "chat") handlers?.onChat(payload.value);
        if (payload.case === "status") handlers?.onStatus(payload.value);
        if (payload.case === "pullRequest") handlers?.onPullRequest(payload.value);
      },
      // Snapshots can overtake the welcome.
      onSnapshot: (snapshot) => handlers?.onSnapshot(snapshot),
      onClose,
    };
  };
  return connect<Entities>(open, start, storage()?.getItem(TICKET_KEY) ?? undefined);
}

/** For this tab only, so that a second one is a second player. undefined without a browser. */
function storage(): Storage | undefined {
  try {
    return globalThis.sessionStorage;
  } catch {
    return undefined; // the browser forbids it
  }
}

/** Enters the world. */
export function play(connection: Connection, name: string) {
  send(connection, { case: "play", value: { name } });
}

/** Asks for a new law, in one's own words. */
export function propose(connection: Connection, text: string) {
  send(connection, { case: "propose", value: { text } });
}

/** Says something to everybody. */
export function say(connection: Connection, text: string) {
  send(connection, { case: "say", value: { text } });
}

function send(connection: Connection, payload: MessageInitShape<typeof ClientMessageSchema>["payload"]) {
  connection.send(
    toBinary(ClientMessageSchema, create(ClientMessageSchema, { payload: payload ?? { case: undefined } })),
  );
}
