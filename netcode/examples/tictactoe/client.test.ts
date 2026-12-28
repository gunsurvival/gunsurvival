import { afterAll, beforeAll, expect, test } from "bun:test";
import { join } from "node:path";
import { connect, webSocket } from "../../ts/src/net";

type Table = { board: number[]; turn: number; winner: number };

const PORT = 8791;
let server: Bun.Subprocess | undefined;

beforeAll(async () => {
  const binary = join(import.meta.dir, "../../bin/tictactoe");
  const build = Bun.spawnSync(["go", "build", "-o", binary, "."], { cwd: import.meta.dir });
  if (!build.success) throw new Error(build.stderr.toString());
  server = Bun.spawn([binary, "-addr", `:${PORT}`], { stderr: "ignore" });
  while (!(await fetch(`http://localhost:${PORT}`).catch(() => undefined))) await Bun.sleep(20);
}, 120_000); // the first build on a machine is slow
afterAll(() => server?.kill());

/** A player who keeps the newest table and can wait for one. */
async function sitDown() {
  let table: Table | undefined;
  let check = () => {};
  const connection = await connect(webSocket(new URL(`ws://localhost:${PORT}`)), () => ({
    onMessage(data) {
      table = JSON.parse(new TextDecoder().decode(data));
      check();
    },
    onClose() {},
  }));
  return {
    id: connection.player,
    play: (square: number) => connection.send(new TextEncoder().encode(String(square))),
    leave: () => connection.close(),
    until: (ok: (table: Table) => boolean) =>
      new Promise<Table>((resolve) => {
        check = () => {
          if (table && ok(table)) resolve(table);
        };
        check();
      }),
  };
}

test("two players finish a game", async () => {
  const a = await sitDown();
  const b = await sitDown();
  await a.until((t) => t.turn === a.id);
  const moves = [
    { square: 0, who: a },
    { square: 3, who: b },
    { square: 1, who: a },
    { square: 4, who: b },
    { square: 2, who: a },
  ];
  for (const [played, { square, who }] of moves.entries()) {
    await who.until((t) => t.board.filter(Boolean).length === played);
    who.play(0); // taken after the first move, so the server ignores it
    who.play(square);
  }
  const table = await b.until((t) => t.winner !== 0);
  expect(table).toEqual({ board: [a.id, a.id, a.id, b.id, b.id, 0, 0, 0, 0], turn: b.id, winner: a.id });

  await expect(sitDown()).rejects.toThrow("refused"); // the table is full
  a.leave();
  b.leave();
});
