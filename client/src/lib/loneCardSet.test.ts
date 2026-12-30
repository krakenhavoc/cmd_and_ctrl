// loneCardSet.test.ts — #9902: which card-set prompts answer themselves.
import { describe, expect, it } from "vitest";
import { loneCardSet, loneCardSetNoticeRequest, loneCardSetText } from "./loneCardSet";
import { L } from "./labels";
import type { CardView, GameView, PendingChoiceView } from "./protocol";

const me = "p1";
const card = (id: string, name: string): CardView =>
  ({ instance_id: id, name, owner: me, controller: me }) as CardView;

function viewWith(hand: string[], battlefield: string[]): GameView {
  return {
    battlefield: {
      kind: "battlefield",
      count: battlefield.length,
      cards: battlefield.map((id) => card(id, id)),
    },
    seats: [
      { id: me, hand: { kind: "hand", count: hand.length, cards: hand.map((id) => card(id, id)) } },
    ],
  } as unknown as GameView;
}

// Necrogoyf's "discard a card" with Llanowar Elves the only card in hand.
const necrogoyf = {
  id: "c1",
  kind: "choose_cards",
  chooser: me,
  from_player: me,
  count: 1,
  source: "Necrogoyf",
  reason: "discard a card",
  choose_min: 1,
  choose_max: 1,
  options: [card("elves", "Llanowar Elves")],
} as unknown as PendingChoiceView;

// An edict with one creature.
const edict = {
  id: "c2",
  kind: "sacrifice_choice",
  chooser: me,
  from_player: me,
  count: 1,
  source: "Fleshbag Marauder",
  options: [card("bear", "Grizzly Bears")],
} as unknown as PendingChoiceView;

// Benthic Anomaly: choose a creature that player controls, with one.
const anomaly = {
  id: "c3",
  kind: "their_permanents",
  chooser: me,
  from_player: "p2",
  count: 1,
  source: "Benthic Anomaly",
  choose_min: 1,
  choose_max: 1,
  options: [card("knight", "Knight of Autumn")],
} as unknown as PendingChoiceView;

describe("loneCardSet", () => {
  it("answers a discard of the only card in hand", () => {
    expect(loneCardSet(necrogoyf, viewWith(["elves"], []), me)).toEqual(["elves"]);
  });

  it("answers an edict with one creature", () => {
    expect(loneCardSet(edict, viewWith([], ["bear"]), me)).toEqual(["bear"]);
    // "Each player sacrifices a creature" asks a choose_cards leg (#3664).
    const leg = {
      ...necrogoyf,
      choose_destination: "sacrifice",
      options: [card("bear", "Grizzly Bears")],
    };
    expect(loneCardSet(leg, viewWith([], ["bear"]), me)).toEqual(["bear"]);
  });

  it("answers a choose-a-permanent pick with one permanent", () => {
    expect(loneCardSet(anomaly, viewWith([], ["knight"]), me)).toEqual(["knight"]);
  });

  it("answers an exact pick of every eligible card (Frantic Search, two in hand)", () => {
    const two = {
      ...necrogoyf,
      choose_min: 2,
      choose_max: 2,
      options: [card("a", "A"), card("b", "B")],
    };
    expect(loneCardSet(two, viewWith(["a", "b"], []), me)).toEqual(["a", "b"]);
  });

  it("asks when there is a real choice", () => {
    const twoCards = { ...necrogoyf, options: [card("a", "A"), card("b", "B")] };
    expect(loneCardSet(twoCards, viewWith(["a", "b"], []), me)).toBeNull();
    // "You may discard a card": none is an answer too.
    expect(loneCardSet({ ...necrogoyf, choose_min: 0 }, viewWith(["elves"], []), me)).toBeNull();
    const twoCreatures = { ...edict, options: [card("bear", "Bears"), card("elk", "Elk")] };
    expect(loneCardSet(twoCreatures, viewWith([], ["bear", "elk"]), me)).toBeNull();
  });

  it("reads the eligible filter", () => {
    const filtered = { ...necrogoyf, options: [card("a", "A"), card("b", "B")], eligible: ["b"] };
    expect(loneCardSet(filtered, viewWith(["a", "b"], []), me)).toEqual(["b"]);
  });

  it("asks when the pick has somewhere to go or a cost of declining", () => {
    expect(
      loneCardSet({ ...necrogoyf, choose_destination: "battlefield" }, viewWith(["elves"], []), me),
    ).toBeNull();
    expect(loneCardSet({ ...necrogoyf, decline_draws: 1 }, viewWith(["elves"], []), me)).toBeNull();
  });

  it("asks when the card is only seen in the prompt", () => {
    // A card looked at from the top of the library is in no visible zone.
    expect(loneCardSet(necrogoyf, viewWith([], []), me)).toBeNull();
  });

  it("asks someone else's prompt, or one answered on another's behalf", () => {
    expect(loneCardSet(necrogoyf, viewWith(["elves"], []), "p2")).toBeNull();
    expect(
      loneCardSet({ ...necrogoyf, on_behalf_of: "p3" }, viewWith(["elves"], []), me),
    ).toBeNull();
  });

  it("ignores other prompt kinds", () => {
    expect(
      loneCardSet({ ...necrogoyf, kind: "pick_target" }, viewWith(["elves"], []), me),
    ).toBeNull();
    expect(
      loneCardSet({ ...necrogoyf, kind: "search_library" }, viewWith(["elves"], []), me),
    ).toBeNull();
    expect(loneCardSet(null, viewWith([], []), me)).toBeNull();
  });
});

describe("loneCardSetText", () => {
  it("names the source and what went", () => {
    expect(loneCardSetText(necrogoyf, ["elves"])).toBe(
      "Necrogoyf: Llanowar Elves, your only choice",
    );
    const two = { ...necrogoyf, options: [card("a", "Alpha"), card("b", "Beta")] };
    expect(loneCardSetText(two, ["a", "b"])).toBe("Necrogoyf: Alpha, Beta, your only choices");
    expect(loneCardSetText({ ...edict, source: undefined }, ["bear"])).toBe(
      "Chosen for you: Grizzly Bears, your only choice",
    );
  });

  it("is a step request that blocks nothing", () => {
    const r = loneCardSetNoticeRequest("x");
    expect(r.rank).toBe("step");
    expect(r.label).toBe(L.loneAnswerNotice);
    expect(r.row ?? []).toEqual([]);
  });
});
