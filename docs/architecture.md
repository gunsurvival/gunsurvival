# Architecture

One Go server decides everything that happens. The client shows it, and guesses its own player's
movement and shots so that keys respond at once.

## Who may import what

The linters enforce these tables: `.golangci.yml` (depguard) and `biome.json`. They are allow lists, so a new
package or folder fails lint until it has a rule. When a rule is in your way, the code is usually in the wrong
place; change the rule and this table only when the design itself changes.

| Library | Job | May import |
| --- | --- | --- |
| `netcode` | Rooms, real time and locking, snapshots, inputs | The standard library, without `net` |
| `netcode/ws`, `netcode/wt` | Connections over WebSocket and WebTransport | `netcode` and their one dependency |
| `netcode/ts` | The browser's half. Its main entry is pure logic; `/net` connects | Nothing |

`netcode` is a Go module and a TypeScript package of its own, so that other games can use it. The game is not
among its dependencies, so it cannot import the game even by accident. See [its README](../netcode/README.md).

| Server package | Job | May import |
| --- | --- | --- |
| `cmd/gunsurvival` | Flags, wiring, shutdown | `match`, `netcode/ws`, `netcode/wt` |
| `cmd/rules` | Exports `rules` to the browser as WebAssembly | `rules` |
| `internal/match` | Plays the game in a room: which numbers travel, and the rare messages | `game`, `rules`, `gen`, `netcode` |
| `internal/game` | The world, as an entity component system | `rules`, Ark, a few pure standard packages |
| `internal/rules` | What both sides must compute alike: the map, walking, guns, the flight of bullets | `math`, `math/rand/v2` |

| Client folder | Job | May import |
| --- | --- | --- |
| `src/main.ts` | Wiring and the frame loop | Everything |
| `src/net` | Joining the game, choosing a transport | `game`, `gen`, protobuf, `netcode` |
| `src/input` | Keyboard and mouse | `game` |
| `src/render` | Everything drawn with Pixi | `game`, `assets`, `pixi.js` |
| `src/ui` | Menu, HUD and death screen, as plain DOM and CSS | `game`, `assets`, its fonts |
| `src/audio` | Every sound, made from scratch with Web Audio | `game` |
| `src/assets` | Where the pictures are | The numbers in `game/entities.ts` |
| `src/game` | The world as this player sees it. No DOM, no clock | `netcode`'s main entry |

## One keypress

1. Each tick (60 per second) the client reads the keys, rounds them to what the wire can hold, plays them with
   `rules`, and sends the input with a number and with the tick that was on screen. Over WebTransport the packet
   repeats the last ones. A shot appears at once.
2. The room keeps a few inputs waiting so that uneven arrival does not show, and plays one per tick. A client
   that sends faster gains nothing.
3. The bullet of a player flies through the world as it was on their screen, up to 150 ms back: everything that
   moves has a `Trail`. With a worse connection you aim ahead for the rest, so that others are not hit long after
   they reached cover.
4. Every second tick the room asks for what each player may know (`World.See`), and sends what changed since the
   newest snapshot they are known to have. Who hides is not in it, so a cheat cannot show them.
5. The client takes its own position from the snapshot, replays the inputs the server had not seen, and slides
   any difference away. Everything else is played back a little late, blended between snapshots; how late
   depends on how unevenly snapshots arrive. The bullets of others start in that past and catch up, so that they
   are in the present when they reach the player.

Bullets and happenings never travel as positions. A bullet is one record of its birth, from which both sides
compute the same flight. Both stay listed for 12 ticks after their end, so that a lost packet hides nothing.

## The rules exist once

`internal/rules` is Go. The server calls it, and `make rules` compiles it with [TinyGo](https://tinygo.org) to
`client/src/game/rules.wasm`, which is committed: only who changes the rules needs TinyGo. The server's tests
write `testdata/rules.json` and the client's replay it with the WebAssembly, so forgetting `make rules` fails
`make check`. Only what the client must predict belongs there. Damage, deaths, loot and creatures do not.

## The world is made of parts

`internal/game` is an entity component system on [Ark](https://github.com/mlange-42/ark). An entity is a set of
components (`components.go`) and nothing else: no type switch decides what something does.

- **What it is and has:** `Place`, `Body` (can be touched), `Health` (can be shot), `Trail` (can be shot where it
  was), `Lifetime` (goes away), and one of its own, such as `Grave`.
- **How it reacts:** `OnShot`, `OnTouch`, `OnDeath`, `OnExpiry`, and `Mind`, which runs every tick. Each holds a
  function, so every kind of thing has its own interactions and can borrow those of others.
- **Systems** run in the fixed order of `World.Step`. They look for components, never for a kind of thing.

Rules for this package:

- One file per kind of thing, with what it is made of, its reactions and its numbers.
- While a query runs, entities may not be added or removed, and doing either moves the components of others in
  memory. So reactions and systems call `World.remove`, `World.later` or a `new…` function, which wait, and nobody
  keeps a pointer to a component across them. The linter forbids Ark's own removal.
- Chance comes from `World.rng`, so the same seed and inputs give the same world. A test plays it twice.
- Nothing counts on being alone: two bullets can kill the same thing in one tick.

## Adding things

**An entity**

1. `server/internal/game/<name>.go`: its component, a `new…` function that puts the set together, its reactions.
2. `view.go`: a list in `View`, filled in `See` with what that player may know.
3. `server/internal/match/fields.go`: a kind with its fields, and a loop in `capture`.
4. `client/src/game/entities.ts`: its type, with the same names. `Match.frame` returns it.
5. `client/src/render/<name>-view.ts`: an `EntityView`, and an `EntityLayer` for it in `Scene`.

**A creature**: a row in `statsOf` with its mind and its death, its picture in `assets/pictures.ts`, its size in
`beast-view.ts`. Steps 2 and 3 are done already.

**A gun**: a row in `rules/gun.go`, its shape from above in `gun-shapes.ts`, its bullet in `bullet-shapes.ts`, its
sound, its name and what the feed says in `words.ts`, a share in a loot table. Then `make rules fixtures`.

**A runtime** (what a language gives a player): `game/runtime.go`, or a flag in `rules.Hands` if it changes how
they move or shoot, because then the client must predict it.

**Mischief** (something that happens to everybody): a case in `World.start`, and its words in `words.ts`.

**A happening** (a sound or an effect without a thing): a constant in `happening.go`, a case in `Scene.show`, a
sound in `sounds.ts`.

All these numbers are repeated in `entities.ts`. Add them to `vocabulary_test.go`, run `make fixtures`, and
`vocabulary.test.ts` tells what is missing.

**A player action**: a field in `game.Input`, or `rules.Input` if the client predicts it, and in `realtime()` of
`match`, so it gets a tick and an order. Rare things without a tick are messages in `proto/`.

**A picture**: things that are held or fly are drawn in code; creatures are SVG. Thick outline (`palette.ts`), flat
colours. The interface follows [.superdesign/design-system.md](../.superdesign/design-system.md).

## Measuring the network

Changes to netcode are judged by numbers, not by feel on localhost.

- `make bench-net` runs the real client code against the real server on four simulated networks, over TCP
  and over QUIC datagrams. "Frozen" and "jumps" are the share of frames in which a walking player moved much
  too little or too much on screen; "late" is how old the other player's position is. "Seen" and "counted" are
  the shooter's hits on their own screen and on the server.
- `make bots` fills the development server with players who are not there.
- `?net=wifi`, `?net=mobile` or `?net=bad` on the development page lets you feel the same networks. Add
  `&link=stream` for TCP instead of QUIC.

## When to change what

These are left out on purpose. Each has a sign that its time has come.

| Not here yet | Add it when | Where it goes |
| --- | --- | --- |
| A grid for what is near | `World.See` shows up in a profile. It looks at everything for everybody: 60 shooting players take about 0.4 ms per tick | `game` |
| Returning to one's seat after a lost connection | The POC is done; a turn-based game needs it from the start | `netcode`: a secret in hello, and a seat that outlives its connection |
| A grid for collisions | Profiling shows collision checks dominate a tick | `game` |
| Several rooms | The game has matches, or one room is full | `netcode`: pick the room before `Serve` |
| Several server processes | One machine is full. Rooms share nothing, so each process runs its own | In front of the server |
| Accounts and a database | Something must outlive a room | Its own package, called before joining, never from a tick |

Encoding is not the limit: a snapshot of 100 players takes about 15 µs (`cd netcode && go test . -bench .`).
