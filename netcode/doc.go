// Package netcode is the multiplayer core of a game: rooms, connections, and for
// games in real time also state synchronisation. It knows nothing about any
// particular game. The client's half is the TypeScript package in ts/.
//
// A turn-based game implements [Game] and runs in a [NewRoom]: players send messages,
// and the game answers through its [Host]. See examples/tictactoe.
//
// A game that simulates a world implements [Simulation] and runs in a
// [NewRealtimeRoom]. Players send one input per tick, and the room sends snapshots.
// Both may be lost on the way without harm: inputs are repeated, and a snapshot holds
// what changed since the newest one the client is known to have.
package netcode
