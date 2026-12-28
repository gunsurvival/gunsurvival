import type { OpenTransport } from "./transport";

// The first byte of a frame: server/internal/ws.
const MESSAGE_FRAME = 0;

export function webSocket(url: URL): OpenTransport {
  return (handlers) =>
    new Promise((resolve, reject) => {
      const socket = new WebSocket(url);
      socket.binaryType = "arraybuffer";
      const traffic = { sent: 0, received: 0 };
      socket.onopen = () => {
        socket.onclose = () => handlers.onClose();
        resolve({
          lossy: false,
          traffic,
          sendPacket(data) {
            if (socket.readyState !== WebSocket.OPEN) return;
            traffic.sent += data.length;
            socket.send(data as Uint8Array<ArrayBuffer>);
          },
          close: () => socket.close(),
        });
      };
      socket.onclose = () => reject(new Error("cannot connect"));
      socket.onmessage = (event: MessageEvent<ArrayBuffer>) => {
        const frame = new Uint8Array(event.data);
        const data = frame.subarray(1);
        if (frame[0] === MESSAGE_FRAME) {
          handlers.onMessage(data);
          return;
        }
        traffic.received += data.length;
        handlers.onPacket(data);
      };
    });
}
