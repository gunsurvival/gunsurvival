import { expect, test } from "bun:test";
import { readingOf } from "./reading";

test("a law is read word by word, and stamped before the world goes on", () => {
  const { text, clauses, signed, stamp } = readingOf(
    { text: "Everybody walks, slowly.", clauses: ["Rolling works."] },
    12,
  );
  const words = [text, ...clauses].flat();
  expect(words.map((word) => word.text)).toEqual(["Everybody", "walks,", "slowly.", "Rolling", "works."]);
  const times = [...words.map(({ at }) => at), signed, stamp, 12];
  expect(times).toEqual(times.toSorted((a, b) => a - b));
});
