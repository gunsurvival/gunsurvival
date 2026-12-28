/**
 * The client's half of the multiplayer core in netcode/: prediction and playback. It has no
 * clock, DOM or network, so game logic may import it. Connections are in ./net.
 */
export { type Entity, type Field, type Kind, round } from "./field";
export type { Numbered } from "./input";
export { Prediction, type PredictionOptions } from "./prediction";
export type { Snapshot } from "./snapshot";
export { Timeline } from "./timeline";
