import { describe, expect, it } from "vitest";
import {
  altCostCounterX,
  altCostCountersDefineX,
  altCostPayDefinesX,
  altCostPayX,
  applyCastChoices,
  castHandExileCost,
} from "./targeting";
import { castPreviewParams, castPreviewParamsFromPayload } from "./castPreview";
import type { AlternativeCostView, CardView } from "./protocol";

// #3175: the two hand-exile costs. March of Swirling Mist's "you may
// exile any number of blue cards from your hand" (a picker of zero or
// more, sent as exile_from_hand_ids), and Shining Shoal's pitch of "a
// white card with mana value X", whose pick IS the X announced.

const march: CardView = {
  instance_id: "march",
  name: "March of Swirling Mist",
  owner: "me",
  controller: "me",
  additional_cost: {
    label: "Exile any number of blue cards from your hand",
    exile_from_hand_label: "any number of blue cards from your hand",
    exile_from_hand_options: { cards: ["drake", "sphinx"], min: 0, max: 2 },
  },
};

describe("castHandExileCost", () => {
  it("reads the clause and the hand cards that could pay it", () => {
    expect(castHandExileCost(march, {})).toEqual({
      label: "any number of blue cards from your hand",
      options: ["drake", "sphinx"],
    });
  });

  it("is undefined for a card whose cost exiles nothing from hand", () => {
    expect(castHandExileCost({ ...march, additional_cost: undefined }, {})).toBeUndefined();
    expect(
      castHandExileCost({ ...march, additional_cost: { label: "Discard a card" } }, {}),
    ).toBeUndefined();
  });

  it("offers an empty list when the hand holds nothing that pays", () => {
    const none: CardView = {
      ...march,
      additional_cost: { exile_from_hand_options: { cards: [], min: 0, max: 0 } },
    };
    expect(castHandExileCost(none, {})?.options).toEqual([]);
  });
});

describe("the exile_from_hand_ids wire list", () => {
  it("rides cast_spell, omitted when none were exiled", () => {
    const params: Record<string, unknown> = {};
    applyCastChoices(params, { exileFromHandIDs: ["drake"] });
    expect(params.exile_from_hand_ids).toEqual(["drake"]);
    const none: Record<string, unknown> = {};
    applyCastChoices(none, { exileFromHandIDs: [] });
    expect(none).not.toHaveProperty("exile_from_hand_ids");
  });

  it("reaches the auto-tap preview, since each card lowers the price", () => {
    expect(castPreviewParams({ exileFromHandIDs: ["drake"] }).exileFromHandIDs).toEqual(["drake"]);
    expect(
      castPreviewParamsFromPayload({ exile_from_hand_ids: ["drake"] }).exileFromHandIDs,
    ).toEqual(["drake"]);
  });
});

describe("a pitch bound to X (Shining Shoal)", () => {
  const pitch: AlternativeCostView = {
    key: "pitch",
    label: "Exile a white card with mana value X from your hand",
    pay_options: {
      cards: ["lions", "angel"],
      min: 1,
      max: 1,
      mana_value_equals_x: true,
      mana_values: { lions: 1, angel: 5 },
    },
  };

  it("announces the picked card's mana value as X", () => {
    expect(altCostPayDefinesX(pitch)).toBe(true);
    expect(altCostPayX(pitch, ["angel"])).toBe(5);
    expect(altCostPayX(pitch, ["lions"])).toBe(1);
  });

  it("announces nothing for an ordinary pitch or an empty pick", () => {
    const fow: AlternativeCostView = {
      key: "pitch",
      pay_options: { cards: ["x"], min: 1, max: 1 },
    };
    expect(altCostPayDefinesX(fow)).toBe(false);
    expect(altCostPayX(fow, ["x"])).toBeUndefined();
    expect(altCostPayX(pitch, [])).toBeUndefined();
    expect(altCostPayX(undefined, ["angel"])).toBeUndefined();
  });
});

// #6122: Summons of Saruman's "Flashback—{3}{U}{R}, Exile X cards from your
// graveyard": the number of cards picked is the X, none included.
describe("a flashback that exiles X cards (Summons of Saruman)", () => {
  const flashback: AlternativeCostView = {
    key: "flashback",
    pay_options: { cards: ["a", "b", "c"], min: 0, max: 3, count_from_x: true },
  };

  it("announces the number of cards picked as X", () => {
    expect(altCostPayDefinesX(flashback)).toBe(true);
    expect(altCostPayX(flashback, ["a", "b"])).toBe(2);
    expect(altCostPayX(flashback, [])).toBe(0);
  });
});

describe("a flashback that removes X counters (Light Up the Night)", () => {
  const flashback: AlternativeCostView = {
    key: "flashback",
    label: "Flashback—{3}{R}, Remove X loyalty counters from among planeswalkers you control",
    counter_cost_n: 1,
    counter_cost_kind: "loyalty",
    counter_cost_among: true,
    counter_cost_variable: true,
    counter_cost_max: 7,
    counter_cost_options: [
      { card_id: "chandra", kinds: [{ kind: "loyalty", count: 4 }] },
      { card_id: "jace", kinds: [{ kind: "loyalty", count: 3 }] },
    ],
  };

  it("announces the counters removed as X", () => {
    expect(altCostCountersDefineX(flashback)).toBe(true);
    expect(altCostPayDefinesX(flashback)).toBe(true);
    expect(
      altCostCounterX(flashback, {
        counter_source_ids: ["chandra", "jace"],
        counter_counts: [2, 1],
      }),
    ).toBe(3);
    // No card is pitched, so the pitch reading has nothing to say.
    expect(altCostPayX(flashback, ["chandra"])).toBeUndefined();
  });

  it("announces nothing for a fixed counter removal (Quilled Greatwurm)", () => {
    const fixed: AlternativeCostView = {
      key: "remove_counters_from_graveyard",
      counter_cost_n: 6,
      counter_cost_among: true,
    };
    expect(altCostCountersDefineX(fixed)).toBe(false);
    expect(altCostPayDefinesX(fixed)).toBe(false);
    expect(
      altCostCounterX(fixed, { counter_source_ids: ["a"], counter_counts: [6] }),
    ).toBeUndefined();
  });
});

// #5458 (S82): Firecat Blitz's "Flashback—{R}{R}, Sacrifice X Mountains":
// the number of Mountains picked is the X, so the X prompt never opens.
describe("a flashback that sacrifices X permanents (Firecat Blitz)", () => {
  it("defines X from the sacrifice picker", () => {
    const flashback: AlternativeCostView = {
      key: "flashback",
      sacrifice_options: { cards: ["m1", "m2"], min: 0, max: 0, count_from_x: true },
    };
    expect(altCostPayDefinesX(flashback)).toBe(true);
  });

  it("leaves a fixed sacrifice to the X prompt", () => {
    const dreadReturn: AlternativeCostView = {
      key: "flashback",
      sacrifice_options: { cards: ["a", "b", "c"], min: 3, max: 3 },
    };
    expect(altCostPayDefinesX(dreadReturn)).toBe(false);
  });
});
