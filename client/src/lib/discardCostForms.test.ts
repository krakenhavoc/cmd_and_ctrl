import { describe, it, expect } from "vitest";

import { castDiscardCost, discardCostOf } from "./targeting";
import type { CardView } from "./protocol";

// S82 seam discard-cost-forms (#5458).
describe("castDiscardCost", () => {
  // #5615, Dralnu's Pet: "Kicker—{2}{B}, Discard a creature card".
  const pet = {
    instance_id: "pet",
    name: "Dralnu's Pet",
    optional_costs: [
      {
        index: 0,
        key: "kicker",
        label: "Kicker—{2}{B}, Discard a creature card",
        discard_cards: 1,
        discard_options: { min: 1, max: 1, cards: ["beast"] },
      },
    ],
  } as unknown as CardView;

  it("asks for nothing unkicked", () => {
    expect(discardCostOf(pet, { optionalCosts: [] })).toBe(0);
  });

  it("asks for the kicker's creature card once kicked", () => {
    expect(discardCostOf(pet, { optionalCosts: [0] })).toBe(1);
    expect(castDiscardCost(pet, { optionalCosts: [0] })?.discard_options?.cards).toEqual(["beast"]);
  });

  // #5626, #5631: the server names a random or whole-hand discard.
  it("asks for nothing for a random or whole-hand discard", () => {
    const burst = {
      instance_id: "b",
      name: "Sonic Burst",
      additional_cost: { discard_at_random: 1 },
    } as unknown as CardView;
    const spite = {
      instance_id: "s",
      name: "Kaervek's Spite",
      additional_cost: { discard_hand: true },
    } as unknown as CardView;
    expect(discardCostOf(burst)).toBe(0);
    expect(discardCostOf(spite)).toBe(0);
  });
});
