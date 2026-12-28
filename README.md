# Gun Survival

A 2D top-down multiplayer shooter that runs in the browser. The client is TypeScript with
[PixiJS](https://pixijs.com), the server is Go, and they talk over WebTransport, or WebSocket where
that does not work.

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
| `netcode/` | The multiplayer core, a library for any game: [netcode/README.md](netcode/README.md) |
| `server/internal/game` | The rules of the game, without networking or clocks |
| `server/internal/match` | Plays those rules in a netcode room |
| `client/src/game` | The world as one player sees it, and the movement rule |
| `client/src/{net,input,render}` | Connection, controls and drawing |

[docs/architecture.md](docs/architecture.md) explains how the parts fit together and where new code goes.

`make check` runs every linter and test (`make -j check` is faster), and `make fmt` formats everything.
`make setup` also turns on a pre-push hook that scans for secrets and lints what you push.

## License

The game is [AGPL-3.0-or-later](LICENSE); the library in `netcode/` is [Apache-2.0](netcode/LICENSE). If you run a modified version of the game for other people, you must offer them its
source code; the link in the corner of the game is there for that.
