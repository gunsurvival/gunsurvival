import { expect, test } from "bun:test";
// Written by the server's TestVocabularyMatchesFixture.
import fixture from "../../server/internal/match/testdata/vocabulary.json";
import { BeastKind, beastRadius, Gun, ItemKind, Mischief, Runtime, What } from "./game/entities";
import { Cause } from "./game/people";
import { DARK_SIGHT } from "./render/darkness";
import { MAX_NAME } from "./ui/menu";
import { ITEM_RADIUS } from "./ui/prompt";
import { epitaphs } from "./ui/words";

test("both sides give things the same numbers", () => {
  const { counts, radiusOfBeast, ...numbers } = fixture;
  expect<object>({ BeastKind, Cause, Gun, ItemKind, Mischief, Runtime, What }).toEqual(numbers);
  expect(Object.fromEntries(Object.entries(BeastKind).map(([name, kind]) => [name, beastRadius[kind]]))).toEqual(
    radiusOfBeast,
  );
  expect({ epitaphs: epitaphs.length, nameLength: MAX_NAME, itemRadius: ITEM_RADIUS, darkSight: DARK_SIGHT }).toEqual(
    counts,
  );
});
