import { describe, expect, it } from "vitest";

import {
  applyCastChoices,
  castDiscardCost,
  castExileCardsCost,
  discardCostOf,
  optionalCostPayOptions,
  optionalCostSelection,
} from "./targeting";
import type { CardView } from "./protocol";

// #6084: squad with a cost that is not only mana. Each payment of the
// offer pays its card-shaped half again: Thrill-Kill Disciple discards a
// card per payment, Ruthless Radrat exiles four graveyard cards per
// payment. The index is named once per payment (optionalCostSelection).

const disciple = {
  instance_id: "disciple",
  name: "Thrill-Kill Disciple",
  owner: "me",
  controller: "me",
  optional_costs: [
    {
      index: 0,
      key: "squad",
      label: "Squad—{1}, Discard a card",
      mana_cost: "{1}",
      max_times: 3,
      discard_cards: 1,
    },
  ],
} as unknown as CardView;

function radrat(options: string[]): CardView {
  return {
    instance_id: "radrat",
    name: "Ruthless Radrat",
    owner: "me",
    controller: "me",
    optional_costs: [
      {
        index: 0,
        key: "squad",
        label: "Squad—Exile four cards from your graveyard",
        max_times: Math.max(1, Math.floor(options.length / 4)),
        exile_cost_n: 4,
        exile_cost_label: "four cards",
        exile_cost_options: options,
      },
    ],
  } as unknown as CardView;
}

const nine = ["a", "b", "c", "d", "e", "f", "g", "h", "i"];

describe("squad that discards", () => {
  it("asks for nothing while squad is unpaid", () => {
    expect(discardCostOf(disciple, { optionalCosts: [] })).toBe(0);
  });

  it("asks for one card per payment", () => {
    expect(discardCostOf(disciple, { optionalCosts: [0] })).toBe(1);
    const three = optionalCostSelection(new Map([[0, 3]]));
    expect(three).toEqual([0, 0, 0]);
    expect(discardCostOf(disciple, { optionalCosts: three })).toBe(3);
    expect(castDiscardCost(disciple, { optionalCosts: three })?.label).toBe(
      "Squad—{1}, Discard a card",
    );
  });
});

describe("squad that exiles graveyard cards", () => {
  it("asks for nothing while squad is unpaid", () => {
    expect(castExileCardsCost(radrat(nine), { optionalCosts: [] })).toBeUndefined();
  });

  it("is a fixed graveyard pick of four per payment", () => {
    const one = castExileCardsCost(radrat(nine), { optionalCosts: [0] });
    expect(one?.count).toBe(4);
    expect(one?.options).toEqual(nine);
    expect(one?.manaValueMin).toBeUndefined();
    expect(one?.cost.exile_cost_zone).toBe("graveyard");
    const two = castExileCardsCost(radrat(nine), { optionalCosts: [0, 0] });
    expect(two?.count).toBe(8);
    expect(two?.label).toBe("Squad—Exile four cards from your graveyard ×2");
  });

  it("is an offer that cannot be taken below one payment's worth", () => {
    expect(optionalCostPayOptions(radrat(["a", "b", "c"]).optional_costs![0])).toEqual([]);
    expect(optionalCostPayOptions(radrat(nine).optional_costs![0])).toEqual(nine);
  });

  it("sends the picks as exile_ids beside the repeated index", () => {
    const sent: Record<string, unknown> = {};
    applyCastChoices(sent, { optionalCosts: [0, 0], exileIDs: nine.slice(0, 8) });
    expect(sent.optional_costs).toEqual([0, 0]);
    expect(sent.exile_ids).toEqual(nine.slice(0, 8));
  });
});
