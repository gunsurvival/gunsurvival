/** A network to try the game on. Times are in milliseconds. */
export type NetworkProfile = {
  roundTrip: number;
  /** Average extra delay of one packet, each way. */
  jitter: number;
  /** Share of packets lost, from 0 to 1. */
  loss: number;
  /** Chance that the packet after a lost one is lost too: real losses come in bursts. */
  burst: number;
};

export const networkProfiles = {
  lan: { roundTrip: 2, jitter: 0, loss: 0, burst: 0 },
  wifi: { roundTrip: 40, jitter: 4, loss: 0.005, burst: 0.3 },
  mobile: { roundTrip: 90, jitter: 12, loss: 0.02, burst: 0.3 },
  bad: { roundTrip: 200, jitter: 25, loss: 0.05, burst: 0.3 },
} satisfies Record<string, NetworkProfile>;

/**
 * - `stream`: TCP. Nothing is lost, but a lost packet is sent again and everything
 *   after it waits.
 * - `datagram`: QUIC datagrams. A lost packet stays lost, and packets can overtake
 *   each other.
 */
export type LinkKind = "stream" | "datagram";

type Schedule = (callback: () => void, delay: number) => void;

/** One direction of a simulated network. */
export class SimulatedLink {
  private previousLost = false;
  /** Deliveries of a stream, which must keep their order even when timers do not. */
  private readonly queue: (() => void)[] = [];
  private lastArrival = 0;

  constructor(
    private readonly profile: NetworkProfile,
    private readonly kind: LinkKind,
    private readonly now: () => number = () => performance.now(),
    private readonly schedule: Schedule = setTimeout,
    private readonly random: () => number = Math.random,
  ) {}

  send(deliver: () => void) {
    const { roundTrip, jitter } = this.profile;
    let delay = roundTrip / 2 - Math.log(1 - this.random()) * jitter;
    if (this.kind === "datagram") {
      if (!this.loses()) this.schedule(deliver, delay);
      return;
    }
    // TCP notices a loss about a quarter round trip after later packets arrive, then
    // sends again. Each further loss of the same packet doubles the wait.
    for (let wait = roundTrip * 1.25; this.loses(); wait *= 2) delay += wait;
    this.lastArrival = Math.max(this.lastArrival, this.now() + delay);
    this.queue.push(deliver);
    this.schedule(() => this.queue.shift()?.(), this.lastArrival - this.now());
  }

  private loses() {
    const { loss, burst } = this.profile;
    // Rare enough starts that, with the bursts, the average is still `loss`.
    const start = (loss * (1 - burst)) / (1 - loss);
    this.previousLost = this.random() < (this.previousLost ? burst : start);
    return this.previousLost;
  }
}
