# Gun Survival

See `README.md` for the layout and commands.

- The server decides everything. The client sends what the player wants to do, never a position or a hit.
- `server/internal/game` stays free of networking, clocks, goroutines and unseeded randomness.
- `move` in `client/src/prediction.ts` and `World.ApplyInput` must give the same result. Change them together.
- Treat every client message as hostile: check for NaN, infinity and out-of-range values.
- Change messages in `proto/`, run `make gen`, and commit the generated code. Never edit `gen/` by hand.
- Run `make -j check` before committing. Fix what a linter reports; every `nolint` or `biome-ignore` names
  the rule and the reason.
- `tmp/` holds clones of earlier versions of the game. Use them for gameplay ideas and art only, not for
  code or architecture.
