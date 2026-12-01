import { describe, it, expect } from "vitest";

import { advance, ceilingByPick, openWalk, stepsFor } from "./targeting";
import type { CardView, LegalTargetsView } from "./protocol";

// S82 seam variable-target-counts (#5458): a target count defined by
// text other than the announced X itself.
describe("x_factor", () => {
  // #5514, Erebos's Intervention: "Exile up to twice X target cards".
  const clause = {
    min: 0,
    max: 0,
    count_from_x: true,
    up_to_x: true,
    x_factor: 2,
    cards: ["a", "b"],
  } as LegalTargetsView;
  it("asks for up to twice the announced X", () => {
    const [step] = stepsFor("any", clause, undefined, 1, { xValue: 3 });
    expect(step.min).toBe(0);
    expect(step.max).toBe(6);
  });
});

describe("count_from_counters_removed", () => {
  // #5602, Waxmane Baku: "Remove X ki counters: Tap X target creatures".
  const clause = {
    min: 1,
    max: 1,
    count_from_counters_removed: true,
    cards: ["a", "b", "c"],
  } as LegalTargetsView;
  it("asks for exactly the counters removed", () => {
    const [step] = stepsFor("creature", clause, undefined, -1, { countersRemoved: 2 });
    expect(step.min).toBe(2);
    expect(step.max).toBe(2);
  });
});

describe("max_by_pick", () => {
  // #5628, Reap: "up to X target cards from your graveyard, where X is the
  // number of black permanents target opponent controls".
  const card = { instance_id: "reap", name: "Reap" } as unknown as CardView;
  const clauses = [
    { min: 1, max: 1, players: ["opp1", "opp2"] },
    {
      min: 0,
      max: 0,
      cards: ["g1", "g2", "g3"],
      max_by_pick: { slot: 0, max: { opp1: 2, opp2: 0 } },
    },
  ] as LegalTargetsView[];

  it("bounds the cards by the opponent picked", () => {
    const steps = stepsFor("any", undefined, clauses, -1, {});
    const t = openWalk(card, steps, {});
    expect(t.step).toBe(0);
    const next = advance({ ...t, picked: [{ kind: "player", id: "opp1" }] });
    expect(next?.step).toBe(1);
    expect(next?.min).toBe(0);
    expect(next?.max).toBe(2);
  });

  it("skips the cards when the opponent fixes a ceiling of zero", () => {
    const steps = stepsFor("any", undefined, clauses, -1, {});
    const t = openWalk(card, steps, {});
    expect(advance({ ...t, picked: [{ kind: "player", id: "opp2" }] })).toBeNull();
    expect(ceilingByPick(steps[1], [{ kind: "player", id: "opp2", slot: 0 }])).toBe(0);
  });
});
