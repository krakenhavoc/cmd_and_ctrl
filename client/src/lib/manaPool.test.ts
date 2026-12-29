import { describe, expect, it } from "vitest";
import {
  manaLostAtStepEnd,
  manaPoolGroups,
  manaPoolOf,
  manaPoolRuns,
  manaPoolTotal,
} from "./manaPool";
import type { ManaPoolRun } from "./protocol";

describe("mana_pool runs (#3041)", () => {
  it("totals the counts, not the runs", () => {
    const pool: ManaPoolRun[] = [
      { color: "G", count: 1048576 },
      { color: "R", count: 1 },
    ];
    expect(manaPoolTotal(pool)).toBe(1048577);
    expect(manaPoolTotal(undefined)).toBe(0);
  });

  it("folds adjacent letters of one colour, as the server does", () => {
    expect(manaPoolOf("G", "G", "C", "G")).toEqual([
      { color: "G", count: 2 },
      { color: "C", count: 1 },
      { color: "G", count: 1 },
    ]);
  });

  it("reads a frame recorded before runs, one letter per mana", () => {
    const legacy = ["G", "G", "U"] as unknown as ManaPoolRun[];
    expect(manaPoolRuns(legacy)).toEqual([
      { color: "G", count: 1 },
      { color: "G", count: 1 },
      { color: "U", count: 1 },
    ]);
    expect(manaPoolTotal(legacy)).toBe(3);
  });
});

describe("what the pool pips tell apart (#9866)", () => {
  const pool: ManaPoolRun[] = [
    { color: "G", count: 1 },
    { color: "R", count: 2, keeps: true },
    { color: "G", count: 2, restrictions: ["type:creature"] },
    { color: "R", count: 1 },
    { color: "G", count: 3 },
  ];

  it("sums by colour, then ordinary, restricted and kept", () => {
    expect(manaPoolGroups(pool)).toEqual([
      { color: "R", count: 1, restricted: false, keeps: false },
      { color: "R", count: 2, restricted: false, keeps: true },
      { color: "G", count: 4, restricted: false, keeps: false },
      { color: "G", count: 2, restricted: true, keeps: false },
    ]);
    expect(manaPoolGroups(undefined)).toEqual([]);
  });

  it("counts only the mana the step's end takes", () => {
    expect(manaLostAtStepEnd(pool)).toBe(7);
    expect(manaLostAtStepEnd([{ color: "B", count: 3, keeps: true }])).toBe(0);
    expect(manaLostAtStepEnd(undefined)).toBe(0);
  });
});
