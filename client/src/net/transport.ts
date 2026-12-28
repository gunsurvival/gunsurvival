export type TransportHandlers = {
  /** Something that arrives for certain and in order. */
  onMessage(data: Uint8Array): void;
  /** Something that may be lost, or arrive after a newer one. */
  onPacket(data: Uint8Array): void;
  onClose(): void;
};

export interface Transport {
  /** Whether packets can be lost. If not, there is no point in repeating anything. */
  readonly lossy: boolean;
  /** Bytes of packets so far. */
  readonly traffic: { sent: number; received: number };
  sendPacket(data: Uint8Array): void;
  close(): void;
}

/** Resolves once connected. */
export type OpenTransport = (handlers: TransportHandlers) => Promise<Transport>;
