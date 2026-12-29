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
| `cmd/gunsurvival` | Flags, wiring, shutdown. With `-child` it is the process that plays a law on trial or paints an SVG, and that can be killed (`child.go`) | `match`, `maintainer`, `pictures`, `pull`, `trial`, `netcode/ws`, `netcode/wt` |
| `cmd/rules` | Exports `rules` to the browser as WebAssembly | `rules` |
| `internal/match` | Plays the game in a room: which numbers travel, and the rare messages | `banter`, `bots`, `game`, `rules`, `law`, `pull`, `gen`, `netcode` |
| `internal/game` | The world, as an entity component system | `rules`, `law`, Ark, Starlark, a few pure standard packages |
| `internal/law` | What a law can say: every setting with its limits, and the book that laws are folded into | `rules`, Starlark |
| `internal/bots` | Players who are not there: they see what a player sees, and press the same keys | `game`, `rules` |
| `internal/banter` | What bots write in the chat, and how they take what is written to them: a model, or a few reflexes | The standard library |
| `internal/trial` | Plays a law with bots before it counts | `bots`, `game`, `law`, `rules` |
| `internal/pull` | The queue of wishes, from open to merged or closed | The standard library |
| `internal/maintainer` | The agent that turns a wish into a law. Nothing else talks to [den](https://github.com/den-agent/den) | `game`, `law`, `pictures`, `pull`, `trial`, den |
| `internal/pictures` | Fetches, finds, paints and draws pictures for laws, and serves them | The standard library, `x/image`, `x/net/html`, oksvg |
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

A lost connection does not cost a seat: `match` is a `netcode.Returner`, so the player stays in the world for half a
minute, and the tab comes back to them with the ticket it keeps in `sessionStorage`.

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

## Laws

Players spend a hundred points, a long evening of kills, to change the rules for everybody. So a match sees two
or three laws, and each is made with care. A wish becomes a pull request (`pull`), the agent
(`maintainer`) writes a law for it, the law is played on trial, and only then does it count.
Whoever can pay for one is wanted (`game/wanted.go`): everybody finds them, and a killer takes a fifth of what they saved.

A law is one file in [Starlark](https://github.com/google/starlark-go), a Python that can reach nothing but what
it is given. It has two halves:

- **Settings** (`law`): tables of numbers, looks and names for the world, guns, creatures and the screen. All
  laws in force are folded, oldest first, into one `law.Book`, and the game reads every number from it. No number
  of the game is a constant that a law cannot reach.
- **Hooks** (`game/script.go`, `method.go`, `thing.go`): functions such as `on_shoot` or `every` that the game
  calls, and what they can do to players, creatures and zones. Things that are gone and values out of range are
  ignored or limited instead of failing, because the author cannot see the world.

What keeps it playable, whatever a wish says:

- Every setting has limits, and so has the sum of all laws: how many there are, creatures, bullets, zones, and
  steps per call and tick. The limits are in `law/knobs.go` and `game/legislation.go`.
- `trial` plays a minute with six bots, once without and once with the law, and tells the agent what broke
  and what became different. It runs in a child process with a memory limit, because Starlark counts steps only.
- What this does not stop: a law that waits longer than the trial and then takes gigabytes in a few steps, such as
  `list(range(10**9))`. Run the server with a memory limit and let it restart.
- A law that fails three times is thrown out, and goes back to the agent with the error. After two repairs it is
  gone for good.
- A law lasts twenty minutes, and a fourth one replaces the oldest. Nobody has to vote or pay to get rid of one.
- Whoever corrects a law of their own gets it replaced, instead of a second one that argues with the first.
- The agent draws what its law is about as SVG, which `pictures` paints, in a child process too: a hostile
  drawing takes hours and all memory.
- The agent runs in den's sandbox without a network. `pictures` fetches for it, never from a private address, and
  every picture is decoded and written again before anybody gets it.

When a law comes into force, `World.Halt` stops the whole world for as long as it takes to read it, and `ui/decree.ts` closes ink
over the screen. A second later the law is enacted, so nobody sees the world change, and it is written on the ink.

`stop_time` of a law is something else (`game/timestop.go`): the world goes on without most of those in it. Bullets are
born one tick later in each tick, so they keep their age, and clients draw them where they hang.

With each law the agent also writes down what others could ask for next. The client mixes these with its own
ideas (`ui/ideas.ts`), different ones for each player. They only fill the text box: a wish is signed by hand.

The reference that the agent reads is made from the same tables that check and run a law (`law.Reference`,
`game.ScriptReference`), so it cannot be out of date.

The client gets the folded result as a `Rulebook`: the numbers it must predict go straight into the WebAssembly
rules, the rest are names and looks. It never sees the code of a law.

## Bots

A bot (`bots`) gets the `View` of a player and returns an `Input`, so it cannot cheat. What makes it a person are its
limits: it notices somebody after a moment (`eyes.go`), its mouse is a spring that swings past the target (`hand.go`),
it has eight directions to walk in and gets bored (`feet.go`), and it hates, likes or fears single players (`mood.go`).

Three things change what it does, the strongest first:

1. **Laws.** Bots do not read them, so a law says in `on_bot` what a good player would do now (`game/order.go`):
   wishes such as `hunt` or `flee`, never keys. `bot_skill` and `bot_nerve` are settings like all others. The trial
   plays with the same bots, half of them passing for people, so the agent sees whether they get the point.
2. **Moods.** They come from deaths, and from the chat.
3. **Character**, by chance and for life.

`match/banter.go` sends what players write to a `banter.Talker`, which answers with a line and a deed: insult a bot, and
it hunts you, and says so on your grave. The model only picks from a list of deeds, so whatever somebody writes, the
worst is a bot that is angry at the wrong one. It answers at most every four seconds. Without a model, or when it
fails, `Reflexes` know a few words.

What a bot remembers of a player (`banter/memory.go`) are a few notes that the model wrote itself, how often they killed
each other, and what it felt. It goes into the prompt, and whoever comes back finds their enemies again. It works like the
memory of den, with notes that have IDs and are data, but the model is called directly: a line of chat through a turn of
den took 8 seconds instead of 2, and turns are for the Maintainer. Players have no accounts, so the name is all that a bot
knows them by. `-memory` names the file; without it bots forget when the server stops.

## Adding things

**A setting for laws**: a row in `law/knobs.go` with its limits and one line of help, and the code that reads it
from the book. **Something laws can do**: a row in the tables of `method.go`, `thing.go` or `script.go`. The agent
knows both from the next start on. Add them to `trial/testdata/everything.star`.

**An entity**

1. `server/internal/game/<name>.go`: its component, a `new…` function that puts the set together, its reactions.
2. `view.go`: a list in `View`, filled in `See` with what that player may know.
3. `server/internal/match/fields.go`: a kind with its fields, and a loop in `see`.
4. `client/src/game/entities.ts`: its type, with the same names. `Match.frame` returns it.
5. `client/src/render/<name>-view.ts`: an `EntityView`, and an `EntityLayer` for it in `Scene`.

**An emoji in the style of the game**: an SVG in `client/src/assets/icons/`, its line in `assets/emoji.ts`, and
`Drawn` in `law/book.go`, which the agent reads. Then `make fixtures`. Any other emoji still works: the client
takes the one of the system and gives it an outline.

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

**Something laws can want of a bot**: a key in `orderKeys` of `game/order.go`, and what the bot does about it. **A deed after
a chat**: a `Deed` in `banter`, a line in its prompt, a case in `react`.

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
- `-bots 6` fills up the match until six play. `make dev` does that; a server without the flag has none. They are
  named after processes, save no points and are worth one, so killing them is no way to a wish.
- `?net=wifi`, `?net=mobile` or `?net=bad` on the development page lets you feel the same networks. Add
  `&link=stream` for TCP instead of QUIC.

## When to change what

These are left out on purpose. Each has a sign that its time has come.

| Not here yet | Add it when | Where it goes |
| --- | --- | --- |
| A grid for what is near | `World.See` shows up in a profile. It looks at everything for everybody: 60 shooting players take about 0.4 ms per tick | `game` |
| A grid for collisions | Profiling shows collision checks dominate a tick | `game` |
| Several rooms | The game has matches, or one room is full | `netcode`: pick the room before `Serve` |
| Several server processes | One machine is full. Rooms share nothing, so each process runs its own | In front of the server |
| Accounts and a database | More must outlive a room than what bots remember, which is one file | Its own package, called before joining, never from a tick |

Encoding is not the limit: a snapshot of 100 players takes about 15 µs (`cd netcode && go test . -bench .`).
