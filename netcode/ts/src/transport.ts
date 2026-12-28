export type TransportHandlers = {
  /** Something that arrives for certain and in order. */
  onMessage(data: Uint8Array): void;
  /** Something that may be lost, or arrive after a newer one. */
  onPacket(data: Uint8Array): void;
  onClose(): void;
};

export interface Transport {
  readonly name: string;
  /** Whether packets can be lost. If not, there is no point in repeating anything. */
  readonly lossy: boolean;
  /** Bytes of packets so far. */
  readonly traffic: { sent: number; received: number };
  /** Call once, right after opening. */
  listen(handlers: TransportHandlers): void;
  sendMessage(data: Uint8Array<ArrayBuffer>): void;
  sendPacket(data: Uint8Array<ArrayBuffer>): void;
  close(): void;
}

/**
 * Resolves once connected.
 *
 * @param ticket from {@link Connection.ticket} of the connection before
 */
export type OpenTransport = (ticket?: string) => Promise<Transport>;

/** The address with the ticket in it: TicketParameter in netcode/session.go. */
export function withTicket(address: URL, ticket: string | undefined): URL {
  const url = new URL(address);
  if (ticket) url.searchParams.set("ticket", ticket);
  return url;
}

/** Tries each in turn: the best one first. */
export function firstThatWorks(...options: OpenTransport[]): OpenTransport {
  return async (ticket) => {
    const errors: unknown[] = [];
    for (const open of options) {
      try {
        return await open(ticket);
      } catch (error) {
        errors.push(error);
      }
    }
    throw new AggregateError(errors, "cannot connect");
  };
}
