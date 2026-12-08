import { describe, expect, it } from "vitest";
import { optionalCostSelection, withoutGroupMates } from "./targeting";
import type { OptionalCostView } from "./protocol";

// S9-12: Traverse Valley's "Kicker—Forage" is two kicker offers in one
// exclusive group; ticking one unticks the other, so the announcement
// never pays both (the server refuses it).

const offers: OptionalCostView[] = [
  {
    index: 0,
    key: "kicker",
    label: "Kicker—Forage: exile three cards from your graveyard",
    exclusive_group: "forage",
  },
  { index: 1, key: "kicker", label: "Kicker—Forage: sacrifice a Food", exclusive_group: "forage" },
  { index: 2, key: "buyback", label: "Buyback {3}" },
];

describe("withoutGroupMates", () => {
  it("unticks the other cost of the group", () => {
    const paying = new Map([
      [0, 1],
      [1, 1],
      [2, 1],
    ]);
    expect(optionalCostSelection(withoutGroupMates(offers, paying, 1))).toEqual([1, 2]);
  });

  it("leaves costs outside a group alone", () => {
    const paying = new Map([
      [0, 1],
      [2, 1],
    ]);
    expect(optionalCostSelection(withoutGroupMates(offers, paying, 2))).toEqual([0, 2]);
  });
});
