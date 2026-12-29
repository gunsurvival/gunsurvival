# Gun Survival

A 2D top-down multiplayer shooter that runs in the browser. The client is TypeScript with
[PixiJS](https://pixijs.com), the server is Go, and they talk over WebTransport, or WebSocket where
that does not work.

You are a bandit in a forest that turns out to be somebody's production server. Everybody else is a cop, some of the
crates have legs, and the programming languages have gone feral:

- Shoot people, crates and graves for guns, ammunition and medkits. Bullets bounce off rocks, also back at you.
- Stand still in a bush and nobody is told where you are. Or wear an empty crate and be one.
- Kill a language and install its runtime: Go sends out a goroutine that looks like you, Node installs crates, PHP is
  not dead. The crab borrows your gun.
- Three kills in one life get you the crown. The daemons know where you are.
- Do not like the rules? Press L, spend a hundred points and make a wish, in any language: "my gun shoots chickens",
  "one of us is a zombie". An overworked maintainer reviews it, and it counts for everybody.
- Bots fill up an empty forest. They read the chat, and hold grudges.
- About once a minute something happens to everybody. Do not deploy on a Friday.

| Key | |
| --- | --- |
| WASD, mouse | Run, aim and shoot |
| R, Q or wheel, 1 and 2 | Reload, change guns |
| E | Take what lies here instead of what you have |
| F or right click | Use the runtime |
| T | Regret |
| Enter | Talk to everybody |
| L | Make a wish, for 100 points: 5 for a player, 1 for a creature |

## Run it

You need Go 1.27+, [Bun](https://bun.sh), Node.js and [golangci-lint](https://golangci-lint.run) 2.16+.

```sh
make setup
make dev         # http://localhost:5173, server on :8787
make dev BOTS=0  # the same without bots, which leave when others play
make dev POINTS=0  # earn a wish, instead of beginning with enough points for one
```

`make run` builds everything and serves the game from http://localhost:8787.

### The Maintainer

Laws are written by an agent. The game runs without it, only then nobody can change the rules. It needs Docker
and an OpenAI-compatible gateway, named in `.env` next to this file:

```sh
DEN_URL=http://127.0.0.1:8786
MODEL_BASE_URL=https://gateway.example/v1
MODEL_API_KEY=...
MODEL=claude-sonnet-5-6        # optional, for wishes that say what they want: 15 seconds
CAREFUL_MODEL=claude-opus-5-6  # optional, for those that leave much open: minutes
CHAT_MODEL=claude-sonnet-5-6   # optional, for what bots write in the chat; else MODEL
IMAGE_MODEL=gpt-image-2.5      # optional, for pictures that nobody can find
```

```sh
make agent                          # starts den, the agent's runtime and sandbox
make dev                            # reads .env too
make ask WISH="everybody is a duck" # what the agent makes of a wish, without playing
```

The bots use the same gateway to chat, also without den: they get a call when a player writes something, at most every
four seconds, and now and then about a death. What players write goes to that model. Without it they only know a few words.
What they remember of players is in `server/bots.json`; delete it, and they have forgotten everybody.

### On a server

The server needs Docker and `~/gunsurvival/.env`: the variables above, and

```sh
PORT=8787                             # TCP, and UDP for WebTransport
PICTURE_ORIGIN=http://127.0.0.1:8787  # the same port, for the agent to look at pictures
BOTS=6                                # optional
POINTS=0                              # optional, what everybody begins with
```

`make deploy HOST=example.com` builds the game here, copies it there and starts it.

## Layout

| Path | What it is |
| --- | --- |
| `proto/` | The messages between client and server. Run `make gen` after a change. |
| `netcode/` | The multiplayer core, a library for any game: [netcode/README.md](netcode/README.md) |
| `server/internal/rules` | What the server and the client compute alike. The client runs it as WebAssembly |
| `server/internal/game` | Everything that lives in the forest, without networking or clocks |
| `server/internal/match` | Plays those rules in a netcode room |
| `server/internal/law` | What players can change about the rules |
| `server/internal/{bots,banter}` | Who plays when nobody is there, and what they write |
| `server/internal/{pull,maintainer,trial,pictures}` | How a wish becomes a law |
| `agent/` | The runtime of the agent that writes them |
| `deploy/` | The game in a container |
| `client/src/game` | The world as one player sees it |
| `client/src/{net,input,render,ui,audio}` | Connection, controls, drawing, menu and HUD, sound |
| `.superdesign/` | The design system, and mock-ups of the interface |

[docs/architecture.md](docs/architecture.md) explains how the parts fit together and where new code goes.

`make check` runs every linter and test (`make -j check` is faster), and `make fmt` formats everything.
`make setup` also turns on a pre-push hook that scans for secrets and lints what you push.

## License

The game is [AGPL-3.0-or-later](LICENSE); the library in `netcode/` is [Apache-2.0](netcode/LICENSE). If you run a modified version of the game for other people, you must offer them its
source code; the link in the corner of the game is there for that.
