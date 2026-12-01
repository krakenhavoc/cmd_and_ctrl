import { describe, expect, it } from "vitest";

import {
  exileCostNote,
  exileCostOptionCards,
  exileCostSameGraveyard,
  exileCostWhere,
} from "./exileCost";
import type { CardView, PlayerView, ZoneView } from "./protocol";

// S82 #5458: Night Soil's "Exile two creature cards from a single
// graveyard": the options are in every seat's graveyard, and the picks must
// all share one.

function card(id: string, owner: string): CardView {
  return { instance_id: id, name: id, owner } as CardView;
}

function zone(cards: CardView[]): ZoneView {
  return { kind: "graveyard", count: cards.length, cards } as ZoneView;
}

function seat(id: string, graveyard: CardView[]): PlayerView {
  return { id, name: id, graveyard: zone(graveyard), hand: zone([]) } as unknown as PlayerView;
}

describe("exile cost from a single graveyard", () => {
  const me = seat("me", [card("m1", "me")]);
  const bob = seat("bob", [card("b1", "bob"), card("b2", "bob")]);
  const cat = seat("cat", [card("c1", "cat"), card("c2", "cat")]);
  const ability = {
    exile_cost_options: ["b1", "b2", "c1", "c2"],
    exile_cost_zone: "graveyard" as const,
    exile_cost_single_graveyard: true,
  };

  it("resolves the options out of every seat's graveyard", () => {
    const got = exileCostOptionCards(me, ability, undefined, undefined, [me, bob, cat]);
    expect(got.map((c) => c.instance_id)).toEqual(["b1", "b2", "c1", "c2"]);
  });

  it("lets a pick join only the first pick's graveyard", () => {
    const options = exileCostOptionCards(me, ability, undefined, undefined, [me, bob, cat]);
    expect(exileCostSameGraveyard(options, [], "c1")).toBe(true);
    expect(exileCostSameGraveyard(options, ["b1"], "b2")).toBe(true);
    expect(exileCostSameGraveyard(options, ["b1"], "c1")).toBe(false);
  });

  it("says where the cards come from", () => {
    expect(exileCostWhere(ability)).toBe("in a single graveyard");
    expect(exileCostNote(ability)).toContain("one graveyard");
  });
});
