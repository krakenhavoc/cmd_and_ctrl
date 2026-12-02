import { describe, expect, it } from "vitest";

import {
  applyCastChoices,
  castExileCardsCost,
  optionalCostPayOptions,
  optionalCostSelection,
} from "./targeting";
import type { CardView } from "./protocol";

// #6092: a once-only optional cost that exiles graveyard cards, Redemptor
// Dreadnought's "Fallen Warrior — As an additional cost to cast this
// spell, you may exile a creature card from your graveyard." It ships the
// squad exile's fields (exile_cost_n / exile_cost_options, #6084) with
// max_times 1, and the cast flow asks the same graveyard picker.

function dreadnought(options: string[]): CardView {
  return {
    instance_id: "dreadnought",
    name: "Redemptor Dreadnought",
    owner: "me",
    controller: "me",
    optional_costs: [
      {
        index: 0,
        key: "exile-from-graveyard",
        label: "Exile a creature card from your graveyard",
        max_times: 1,
        exile_cost_n: 1,
        exile_cost_label: "a creature card",
        exile_cost_options: options,
      },
    ],
  } as unknown as CardView;
}

describe("an optional graveyard exile paid once", () => {
  it("asks for nothing while the offer is declined", () => {
    expect(castExileCardsCost(dreadnought(["giant"]), { optionalCosts: [] })).toBeUndefined();
  });

  it("is a fixed graveyard pick of one when taken", () => {
    const taken = optionalCostSelection(new Map([[0, 1]]));
    expect(taken).toEqual([0]);
    const cost = castExileCardsCost(dreadnought(["giant", "ogre"]), { optionalCosts: taken });
    expect(cost?.count).toBe(1);
    expect(cost?.options).toEqual(["giant", "ogre"]);
    expect(cost?.label).toBe("Exile a creature card from your graveyard");
    expect(cost?.cost.exile_cost_zone).toBe("graveyard");
    expect(cost?.fromX).toBe(false);
    expect(cost?.manaValueMin).toBeUndefined();
  });

  it("cannot be taken with no creature card in the graveyard", () => {
    expect(optionalCostPayOptions(dreadnought([]).optional_costs![0])).toEqual([]);
    expect(optionalCostPayOptions(dreadnought(["giant"]).optional_costs![0])).toEqual(["giant"]);
  });

  it("sends the pick as exile_ids beside the index", () => {
    const sent: Record<string, unknown> = {};
    applyCastChoices(sent, { optionalCosts: [0], exileIDs: ["giant"] });
    expect(sent.optional_costs).toEqual([0]);
    expect(sent.exile_ids).toEqual(["giant"]);
  });
});
