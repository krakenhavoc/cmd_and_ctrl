import { describe, expect, it } from "vitest";

import type { CardView, OptionalCostView } from "./protocol";
import { castTargetOverride } from "./targeting";

// multicleave.test.ts — S10-15 (#6479): Cleaver Blow's per-combination
// target clause. The table rides the first of the offers it reads, and
// the ticked offers among its costs pick the set by their bits.

function offer(index: number, extra: Partial<OptionalCostView> = {}): OptionalCostView {
  return {
    index,
    key: `multicleave-${index}`,
    label: "Multicleave {1}",
    mana_cost: "{1}",
    ...extra,
  };
}

const sets = Array.from({ length: 8 }, (_, m) => ({
  target_mode: "creature",
  legal_targets: { cards: [`set-${m}`], min: 1, max: 1 },
}));

const blow: CardView = {
  instance_id: "blow",
  name: "Cleaver Blow",
  owner: "p0",
  controller: "p0",
  target_mode: "creature",
  legal_targets: { cards: ["set-0"], min: 1, max: 1 },
  optional_costs: [
    offer(0, { paid_set_targets: { costs: [0, 1, 2], sets } }),
    offer(1),
    offer(2),
    offer(3),
    offer(4),
    offer(5),
  ],
};

describe("multicleave — the clause of the ticked combination", () => {
  it("picks the set whose bits are the ticked table costs", () => {
    expect(castTargetOverride(blow, { optionalCosts: [] })?.legal_targets?.cards).toEqual([
      "set-0",
    ]);
    expect(castTargetOverride(blow, { optionalCosts: [0] })?.legal_targets?.cards).toEqual([
      "set-1",
    ]);
    expect(castTargetOverride(blow, { optionalCosts: [2] })?.legal_targets?.cards).toEqual([
      "set-4",
    ]);
    expect(castTargetOverride(blow, { optionalCosts: [1, 2] })?.legal_targets?.cards).toEqual([
      "set-6",
    ]);
    expect(
      castTargetOverride(blow, { optionalCosts: [0, 1, 2, 3, 4, 5] })?.legal_targets?.cards,
    ).toEqual(["set-7"]);
  });

  it("ignores offers outside the table", () => {
    expect(castTargetOverride(blow, { optionalCosts: [3, 5] })?.legal_targets?.cards).toEqual([
      "set-0",
    ]);
  });

  it("leaves a card without a table alone", () => {
    const plain: CardView = { ...blow, optional_costs: [offer(0)] };
    expect(castTargetOverride(plain, { optionalCosts: [0] })).toBeUndefined();
  });
});
