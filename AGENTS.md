# Gun Survival

See `README.md` for commands. Read `docs/architecture.md` before adding a package, folder, entity, message or
player action: it says where each goes.

- The server decides everything. The client sends what the player wants to do, never a position or a hit.
- Import rules are linted allow lists (`.golangci.yml`, `biome.json`). When one blocks you, move
  the code to the package that may do it. Do not loosen a rule or silence it to get past the error.
- `netcode/` is a library that other games use too. Nothing about Gun Survival goes in there; if it needs to know
  something about the game, the game passes it in. Its Go and TypeScript halves share a wire format: change
  both, then run `make fixtures`.
- `move` exists in Go and TypeScript and must give the same result. Change both, then run `make fixtures`.
- Treat every client message as hostile: check for NaN, infinity and out-of-range values.
- Change the game's rare messages in `proto/`, run `make gen`, and commit the generated code. Never edit `gen/` by hand.
- Run `make -j check` before committing. Fix what a linter reports; every `nolint` or `biome-ignore` names
  the rule and the reason.
- `tmp/` holds clones of earlier versions of the game. Use them for gameplay ideas and art only, not for
  code or architecture.
- `.gitignore` is an allow list: a new top-level file, or one directly in `client/` or `server/`, stays out of
  git until you add it there. Check `git status` after creating one.
- `notes.md` holds gameplay ideas and decisions, in Vietnamese. Tick off what is done and add new ideas there.
