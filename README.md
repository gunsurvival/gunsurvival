# Gun Survival

A 2D top-down multiplayer shooter that runs in the browser. The client is TypeScript with
[PixiJS](https://pixijs.com), the server is Go, and they talk Protocol Buffers over WebSocket.

Right now you can join, walk around, aim, and see everyone else do the same. There is no shooting yet.

## Run it

You need Go 1.27+, [Bun](https://bun.sh), Node.js and [golangci-lint](https://golangci-lint.run) 2.16+.

```sh
make setup
make dev     # http://localhost:5173, server on :8787
```

`make run` builds everything and serves the game from http://localhost:8787.

## Layout

| Path | What it is |
| --- | --- |
| `proto/` | The messages between client and server. Run `make gen` after a change. |
| `server/internal/game` | The simulation, without networking or clocks |
| `server/internal/room` | Runs one world at 60 ticks per second and sends out 30 snapshots |
| `server/internal/ws` | Connects WebSockets to a room |
| `client/src/prediction.ts` | Moves your own player without waiting for the server |
| `client/src/timeline.ts` | Plays the other players back smoothly |
| `client/src/sprites` | Art from the earlier versions of the game |

`make check` runs every linter and test (`make -j check` is faster), and `make fmt` formats everything.
`make setup` also turns on a pre-push hook that scans for secrets and lints what you push.

## License

[AGPL-3.0-or-later](LICENSE). If you run a modified version for other people, you must offer them its
source code; the link in the corner of the game is there for that.
