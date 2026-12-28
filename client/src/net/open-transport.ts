import {
  firstThatWorks,
  networkProfiles,
  type OpenTransport,
  simulateNetwork,
  webSocket,
  webTransport,
} from "@gunsurvival/netcode/net";

/**
 * WebTransport, or WebSocket where that does not work.
 *
 * In development the page's address can choose: ?transport=websocket, and ?net=bad for a
 * simulated bad network, with &link=stream for TCP instead of QUIC.
 */
export function openTransport(page: URL, development: boolean): OpenTransport {
  const socketUrl = new URL("/ws", page);
  socketUrl.protocol = page.protocol === "https:" ? "wss:" : "ws:";
  const socket = webSocket(socketUrl);
  const best = firstThatWorks(webTransport(new URL("/transport", page)), socket);
  if (!development) return best;

  const query = page.searchParams;
  const open = query.get("transport") === "websocket" ? socket : best;
  const profile = Object.entries(networkProfiles).find(([name]) => name === query.get("net"))?.[1];
  return profile ? simulateNetwork(open, profile, query.get("link") === "stream" ? "stream" : "datagram") : open;
}

export async function askHealth(): Promise<"up" | "full" | "down"> {
  const answer = await fetch("/health", { cache: "no-store" }).catch(() => undefined);
  if (answer?.ok) return "up";
  return answer?.status === 503 ? "full" : "down";
}
