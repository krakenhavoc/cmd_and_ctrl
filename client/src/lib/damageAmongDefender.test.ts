// damageAmongDefender.test.ts — S82 seam S10-19, Butcher Orgg: "You may
// assign this creature's combat damage divided as you choose among
// defending player and/or any number of creatures they control." Any split
// that adds up deals, with no lethal damage owed; damage on an attacked
// planeswalker is the usual assignment and can't be mixed with the player.

import { describe, expect, it } from "vitest";
import { canDealDamage, initialShares, trampleShort, usualMixed } from "./damageAssignment";
import type { DamageShares } from "./damageAssignment";
import type { DamageAssignmentView } from "./protocol";

const orgg: DamageAssignmentView = {
  attacker_card_id: "orgg",
  blocker_card_ids: ["bear", "wall"],
  attacker_power: 6,
  among_defender: true,
  lethal: [2, 5],
};

const atWalker: DamageAssignmentView = {
  ...orgg,
  blocker_card_ids: ["bear", "walker"],
  usual_target_card_id: "walker",
};

const shares = (amounts: Record<string, number>, trample: number): DamageShares => ({
  amounts,
  trample,
});

describe("divided among the defending player and their creatures (S10-19)", () => {
  it("any split that adds up deals, with nothing owed lethal first", () => {
    const s = shares({ bear: 1, wall: 0 }, 5);
    expect(trampleShort(orgg, s)).toEqual([]);
    expect(canDealDamage(orgg, s)).toBe(true);
  });

  it("a split that does not add up does not", () => {
    expect(canDealDamage(orgg, shares({ bear: 1, wall: 0 }, 4))).toBe(false);
  });

  it("opens on the suggested player share", () => {
    const s = initialShares({
      ...orgg,
      suggested: { assignments: [{ blocker_id: "bear", amount: 0 }], trample_to_player: 6 },
    });
    expect(s.trample).toBe(6);
  });

  it("all of it on the attacked planeswalker is the usual assignment", () => {
    expect(canDealDamage(atWalker, shares({ bear: 0, walker: 6 }, 0))).toBe(true);
  });

  it("the planeswalker and the player together are refused", () => {
    const s = shares({ bear: 0, walker: 2 }, 4);
    expect(usualMixed(atWalker, s)).toBe(true);
    expect(canDealDamage(atWalker, s)).toBe(false);
  });
});
