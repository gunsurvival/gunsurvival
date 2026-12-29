# netcode

The multiplayer core of Gun Survival, usable by any game: a Go module for the server and a TypeScript
package for the browser. It knows nothing about Gun Survival.

| Your game | You write | You get |
| --- | --- | --- |
| Turn-based (cards, chess) | `Game`: join, leave, receive a message | A room, connections, messages that arrive in order |
| Real time (shooter, racing, world simulation) | `Simulation`: the same, plus apply an input, step, capture | Also snapshots, prediction and smooth playback |

[examples/tictactoe](examples/tictactoe) is a whole turn-based game. Gun Survival is the example of the other
kind: `server/internal/match` on the server, `client/src/net/join.ts` and `client/src/game/match.ts` in the
browser.

## Server

```go
room := netcode.NewRoom(func(h netcode.Host) netcode.Game { return &myGame{host: h} })
http.Handle("/ws", ws.Handler(room, log))
```

A simulation also describes its numbers once, on the server. Clients learn them when they connect.

```go
netcode.Realtime{
	TickRate: 60, SnapshotEvery: 2,
	Input:    []netcode.Field{netcode.Range("moveX", -1, 1, 1.0/127), netcode.Angle("aim")},
	Entities: []netcode.Kind{{Name: "player", Fields: []netcode.Field{netcode.Range("x", 0, 2000, 1.0/16)}}},
}
```

Start `room.Run(ctx)`, and add package `wt` for WebTransport. `wt.Listen` makes its own certificate when it is
given none; serve its `Info` where the page can fetch it.

A game that also is a `Returner` keeps the seats of players who lost their connection, for as long as it wants.
Give `connect` the `ticket` of the connection before, and the player is who they were: after a reload too, if the
page keeps it in `sessionStorage`. Each ticket works once.

## Browser

`@gunsurvival/netcode/net` connects; `@gunsurvival/netcode` has `Prediction` and `Timeline`.

```ts
const connection = await connect(firstThatWorks(webTransport(infoUrl), webSocket(url)), (connection) => ({
  onMessage(data) {}, // the first one is what the server's Join returned
  onSnapshot(snapshot) {},
  onClose() {},
}));
```

`simulateNetwork` wraps a connection in delay, jitter and loss, to try a game on a bad network.

## What it does about a bad network

- **Your own player** moves at once. The step function you give `Prediction` must do what `Apply` does on the
  server; the library makes sure both get the same numbers.
- **Lost inputs** cost nothing: each packet repeats the previous ones.
- **The round trip** is measured with the inputs and snapshots themselves, without pings: `connection.roundTrip`.
- **Lost snapshots** are not sent again. The next one differs in more places.
- **Uneven arrival** is hidden by two buffers that find their own length, one for inputs on the server and one
  for snapshots in the browser.
- **Aiming at the past**: `Apply` is told how old the world on the player's screen was, so the game can look for
  the target where the player saw it.

`Capture` runs once per player, so a hidden enemy never reaches a cheater's computer.

## Not there yet

- Several rooms behind one address: every server process has as many rooms as you give handlers to.

## License

[Apache-2.0](LICENSE), unlike the game around it, so any game can use it.
