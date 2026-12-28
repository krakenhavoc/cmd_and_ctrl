import { describe, expect, it } from "vitest";

import { costPickHint } from "./costHint";

// #8889: the sheet put its verb in front of whatever label it was sent, so
// Village Rites read "Sacrifice Sacrifice a creature to pay for this
// ability."
describe("costPickHint", () => {
  for (const [verb, label, castName, hint] of [
    [
      "Sacrifice",
      "Sacrifice a creature",
      "Village Rites",
      "Sacrifice a creature to cast Village Rites.",
    ],
    ["Sacrifice", "Sacrifice X lands", "Scapeshift", "Sacrifice X lands to cast Scapeshift."],
    [
      "Sacrifice",
      "Buyback—Sacrifice a land",
      "Constant Mists",
      "Sacrifice a land to cast Constant Mists.",
    ],
    [
      "Sacrifice",
      "Kicker—Forage: sacrifice a Food",
      "Traverse Valley",
      "Sacrifice a Food to cast Traverse Valley.",
    ],
    [
      "Sacrifice",
      "Casualty 1",
      "Cut of the Profits",
      "Casualty 1: choose what to sacrifice to cast Cut of the Profits.",
    ],
    [
      "Choose",
      "Reveal a Dragon card from your hand",
      "Silumgar's Scorn",
      "Reveal a Dragon card from your hand to cast Silumgar's Scorn.",
    ],
    [
      "Choose",
      "3 Elemental creatures (choose or reveal)",
      "Champion",
      "Choose 3 Elemental creatures (choose or reveal) to cast Champion.",
    ],
    ["Return", "X Swamps you control", "Tithe", "Return X Swamps you control to cast Tithe."],
    [
      "Tap",
      "an untapped Vampire you control",
      "New Blood",
      "Tap an untapped Vampire you control to cast New Blood.",
    ],
    ["Sacrifice", "a creature", undefined, "Sacrifice a creature to pay for this ability."],
    // #9286: Gift of Doom, Vesuvan Shapeshifter and Skirk Volcanist turned
    // face up, with the labels Board.svelte sends for them.
    ["Attach", "a creature", undefined, "Attach it to a creature."],
    ["Copy", "another creature", undefined, "Copy another creature."],
    [
      "Sacrifice",
      "permanents you control",
      undefined,
      "Sacrifice permanents you control to pay for this ability.",
    ],
    [
      "Return",
      "Islands you control",
      undefined,
      "Return Islands you control to pay for this ability.",
    ],
  ] as const) {
    it(hint, () => expect(costPickHint(verb, label, castName)).toBe(hint));
  }
});
