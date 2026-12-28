// divideUnit.test.ts: "divide 4" says 4 of what (#9288). The texts are the
// cards' own, one for each shape the catalogue has.

import { get } from "svelte/store";
import { describe, expect, it, vi } from "vitest";

import { divideAmount, divideText, divideUnit } from "./divideUnit";
import type { CardView } from "./protocol";
import { begin, cancel } from "./targeting";

describe("divideUnit", () => {
  it.each([
    [
      "Fury deals 4 damage divided as you choose among any number of target creatures and/or planeswalkers.",
      "damage",
    ],
    [
      "Prevent the next 4 damage that would be dealt this turn to any number of targets, divided as you choose.",
      "damage to prevent",
    ],
    [
      "Trample\nWhen Verdurous Gearhulk enters, distribute four +1/+1 counters among any number of target creatures you control.",
      "+1/+1 counters",
    ],
    ["Distribute X -1/-1 counters among any number of target creatures.", "-1/-1 counters"],
    [
      "Remove an indestructible counter from Myojin of Towering Might: Distribute eight +1/+1 counters among any number of target creatures you control.",
      "+1/+1 counters",
    ],
  ])("%s", (text, unit) => {
    expect(divideUnit(text)).toBe(unit);
  });

  it("says nothing it can't read", () => {
    expect(divideUnit(undefined)).toBe("");
    // Damage elsewhere on the card is not what is divided.
    expect(divideUnit("Bolt deals 3 damage to any target.\nDivided we fall.")).toBe("");
    expect(
      divideUnit(
        "Deals 2 damage divided as you choose.\nDistribute two +1/+1 counters among creatures.",
      ),
    ).toBe("");
  });

  it("puts the amount in front, one counter in the singular", () => {
    const counters = "Distribute +1/+1 counters among target creatures.";
    expect(divideAmount(1, counters)).toBe("1 +1/+1 counter");
    expect(divideAmount(4, counters)).toBe("4 +1/+1 counters");
    expect(divideAmount("X", "X damage divided as you choose")).toBe("X damage");
    expect(divideAmount(4, "")).toBe("4");
  });
});

describe("divideText", () => {
  it("is the text of the card being divided, and only then", async () => {
    vi.stubGlobal("fetch", async () => Response.json({ oracle_text: "3 damage divided" }));
    const card = (scryfall_id: string, divide?: { total: number }) =>
      ({
        instance_id: scryfall_id,
        name: "Arc Lightning",
        scryfall_id,
        legal_targets: { min: 1, max: 3, divide },
      }) as unknown as CardView;
    begin(card("arc", { total: 3 }), "any");
    await vi.waitFor(() => expect(get(divideText)).toBe("3 damage divided"));
    cancel();
    expect(get(divideText)).toBe("");
    begin(card("arc"), "any");
    expect(get(divideText)).toBe("");
    cancel();
    vi.unstubAllGlobals();
  });
});
