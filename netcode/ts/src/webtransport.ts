import { type OpenTransport, type TransportHandlers, withTicket } from "./transport";

// A network that blocks UDP answers nothing at all, so do not wait long before falling back.
const TIMEOUT_MS = 2500;
const LENGTH_BYTES = 4;

type Info = { port: number; path: string; certificate_hash?: string };

/** @param info where the server serves Server.Info of netcode/wt */
export function webTransport(info: URL): OpenTransport {
  return async (ticket) => {
    if (!("WebTransport" in globalThis)) throw new Error("WebTransport: not in this browser");
    const response = await fetch(info, { signal: AbortSignal.timeout(TIMEOUT_MS) });
    if (!response.ok) throw new Error(`WebTransport: ${info} answered ${response.status}`);
    const { port, path, certificate_hash: hash }: Info = await response.json();

    const session = new WebTransport(withTicket(new URL(`https://${info.hostname}:${port}${path}`), ticket), {
      congestionControl: "low-latency",
      ...(hash && { serverCertificateHashes: [{ algorithm: "sha-256", value: fromBase64(hash) }] }),
    });
    session.closed.catch(() => {}); // reported by listen, or by ready below
    try {
      return await within(TIMEOUT_MS, start(session));
    } catch (error) {
      session.close();
      throw error;
    }
  };
}

async function start(session: WebTransport): ReturnType<OpenTransport> {
  await session.ready;
  // The server opens the one stream that carries messages, each after its length.
  const { value: stream } = await session.incomingBidirectionalStreams.getReader().read();
  if (!stream) throw new Error("WebTransport: closed at once");
  const messages = (stream as WebTransportBidirectionalStream).writable.getWriter();
  const packets = session.datagrams.writable.getWriter();
  const traffic = { sent: 0, received: 0 };
  // A failed write means the session is over, which `closed` reports.
  const ignore = () => {};

  return {
    name: "WebTransport",
    lossy: true,
    traffic,
    listen(handlers) {
      const onPacket = (data: Uint8Array) => {
        traffic.received += data.length;
        handlers.onPacket(data);
      };
      session.closed.then(handlers.onClose, handlers.onClose);
      readMessages(stream.readable, handlers.onMessage).catch(ignore);
      readAll(session.datagrams.readable, onPacket).catch(ignore);
      // A packet too large for a datagram comes as a stream of its own.
      readAll(session.incomingUnidirectionalStreams, (large: ReadableStream<Uint8Array>) => {
        new Response(large as ReadableStream<Uint8Array<ArrayBuffer>>).bytes().then(onPacket, ignore);
      }).catch(ignore);
    },
    sendMessage(data) {
      const frame = new Uint8Array(LENGTH_BYTES + data.length);
      new DataView(frame.buffer).setUint32(0, data.length, true);
      frame.set(data, LENGTH_BYTES);
      messages.write(frame).catch(ignore);
    },
    sendPacket(data) {
      traffic.sent += data.length;
      packets.write(data).catch(ignore);
    },
    close: () => session.close(),
  };
}

async function readAll<T>(stream: ReadableStream<T>, handle: (value: T) => void) {
  const reader = stream.getReader();
  for (;;) {
    const { value, done } = await reader.read();
    if (done) return;
    handle(value);
  }
}

async function readMessages(stream: ReadableStream<Uint8Array>, onMessage: TransportHandlers["onMessage"]) {
  let waiting = new Uint8Array();
  await readAll(stream, (chunk) => {
    const joined = new Uint8Array(waiting.length + chunk.length);
    joined.set(waiting);
    joined.set(chunk, waiting.length);
    waiting = joined;
    while (waiting.length >= LENGTH_BYTES) {
      const end = LENGTH_BYTES + new DataView(waiting.buffer, waiting.byteOffset).getUint32(0, true);
      if (waiting.length < end) return;
      const message = waiting.subarray(LENGTH_BYTES, end);
      waiting = waiting.subarray(end);
      onMessage(message);
    }
  });
}

function within<T>(ms: number, promise: Promise<T>): Promise<T> {
  const timeout = new Promise<never>((_, reject) => {
    setTimeout(() => reject(new Error("WebTransport: no answer")), ms);
  });
  return Promise.race([promise, timeout]);
}

function fromBase64(text: string) {
  return Uint8Array.from(atob(text), (c) => c.charCodeAt(0));
}
