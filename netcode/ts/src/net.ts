/** Connections to a server that runs netcode/. */
export { type Connection, connect, type Handlers } from "./connection";
export { type LinkKind, type NetworkProfile, networkProfiles } from "./simulated-link";
export { simulateNetwork } from "./simulated-transport";
export { firstThatWorks, type OpenTransport, type Transport } from "./transport";
export { webSocket } from "./websocket";
export { webTransport } from "./webtransport";
