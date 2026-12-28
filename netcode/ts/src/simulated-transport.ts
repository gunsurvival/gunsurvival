import { type LinkKind, type NetworkProfile, SimulatedLink } from "./simulated-link";
import type { OpenTransport } from "./transport";

/** Makes a good connection behave like a worse one. Messages, unlike packets, are left alone. */
export function simulateNetwork(open: OpenTransport, profile: NetworkProfile, kind: LinkKind): OpenTransport {
  return async (ticket) => {
    const up = new SimulatedLink(profile, kind);
    const down = new SimulatedLink(profile, kind);
    const real = await open(ticket);
    return {
      ...real,
      name: `${real.name}, simulated ${kind}`,
      lossy: kind === "datagram",
      listen: (handlers) => real.listen({ ...handlers, onPacket: (data) => down.send(() => handlers.onPacket(data)) }),
      sendPacket: (data) => up.send(() => real.sendPacket(data)),
    };
  };
}
