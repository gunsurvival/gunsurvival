import type { Law } from "./laws";

// Before the first word: the number and the name. After the last one: who wished for it, the
// stamp, and a moment to look at all of it. Together they are fanfare in server/internal/match/laws.go.
const INTRO = 1.9;
const OUTRO = 3.7;
const STAMP_AFTER = 0.9;
// Eyes rest at the end of a line and at a comma, for as long as so many letters take.
const LINE_REST = 8;
const COMMA_REST = 4;

export type Word = { text: string; at: number };

/** When everything appears while a law is read out, in seconds. */
export type Reading = { text: Word[]; clauses: Word[][]; signed: number; stamp: number };

/**
 * One word after the other, as fast as one reads.
 *
 * @param seconds how long the world stands still for it, which the server derives from its length
 */
export function readingOf({ text, clauses }: Pick<Law, "text" | "clauses">, seconds: number): Reading {
  let letters = 0;
  const lines = [text, ...clauses].map((line) => {
    const words = line.split(/\s+/).map((word) => {
      const at = letters;
      letters += word.length + 1 + (/[,;:.!?]$/.test(word) ? COMMA_REST : 0);
      return { text: word, at };
    });
    letters += LINE_REST;
    return words;
  });
  const each = Math.max(0, seconds - INTRO - OUTRO) / letters;
  const [first = [], ...others] = lines.map((line) => line.map((word) => ({ ...word, at: INTRO + word.at * each })));
  const signed = INTRO + letters * each;
  return { text: first, clauses: others, signed, stamp: signed + STAMP_AFTER };
}
