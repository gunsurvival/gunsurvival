import { type OpenTransport, withTicket } from "./transport";

// The first byte of every frame: netcode/ws.
const MESSAGE_FRAME = 0;
const PACKET_FRAME = 1;

export function webSocket(url: URL): OpenTransport {
  return (ticket) =>
    new Promise((resolve, reject) => {
      const socket = new WebSocket(withTicket(url, ticket));
      socket.binaryType = "arraybuffer";
      const traffic = { sent: 0, received: 0 };
      const send = (kind: number, data: Uint8Array) => {
        if (socket.readyState !== WebSocket.OPEN) return;
        const frame = new Uint8Array(1 + data.length);
        frame[0] = kind;
        frame.set(data, 1);
        socket.send(frame);
      };
      socket.onclose = () => reject(new Error("WebSocket: cannot connect"));
      socket.onopen = () =>
        resolve({
          name: "WebSocket",
          lossy: false,
          traffic,
          listen({ onMessage, onPacket, onClose }) {
            socket.onclose = () => onClose();
            socket.onmessage = (event: MessageEvent<ArrayBuffer>) => {
              const frame = new Uint8Array(event.data);
              const data = frame.subarray(1);
              if (frame[0] === MESSAGE_FRAME) {
                onMessage(data);
                return;
              }
              traffic.received += data.length;
              onPacket(data);
            };
          },
          sendMessage: (data) => send(MESSAGE_FRAME, data),
          sendPacket(data) {
            traffic.sent += data.length;
            send(PACKET_FRAME, data);
          },
          close: () => socket.close(),
        });
    });
}
