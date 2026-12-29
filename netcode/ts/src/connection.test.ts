import { expect, test } from "bun:test";
import { Connection } from "./connection";
import type { Transport } from "./transport";

test("the round trip leaves out how long the server held an input", async () => {
  const transport = { lossy: false, sendPacket() {} } as unknown as Transport;
  const connection = new Connection({ version: 3, player: 1 }, transport, () => 0);
  connection.measure({ heardSeq: 0, held: 0 });
  expect(connection.roundTrip).toBeUndefined();
  connection.sendInputs([{ seq: 7, input: {} }], 0);
  await Bun.sleep(30);
  connection.measure({ heardSeq: 6, held: 0 }); // it never sent that
  expect(connection.roundTrip).toBeUndefined();
  connection.measure({ heardSeq: 7, held: 20 });
  expect(connection.roundTrip).toBeGreaterThan(5);
  expect(connection.roundTrip).toBeLessThan(25);
});
