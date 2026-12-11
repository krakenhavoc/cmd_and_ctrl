import { describe, expect, it } from "vitest";

import { keywordDivisionProblem, roundRobinKeywords } from "./keywordDivision";

const abilities = [
  { id: "flying", label: "flying" },
  { id: "haste", label: "haste" },
  { id: "ward", label: "ward" },
];

describe("keyword division", () => {
  it("starts round robin over the targets", () => {
    expect(roundRobinKeywords(abilities, ["a", "b"])).toEqual({
      flying: "a",
      haste: "b",
      ward: "a",
    });
    expect(roundRobinKeywords(abilities, [])).toEqual({});
  });

  it("takes a division that gives every ability out and every target one", () => {
    expect(
      keywordDivisionProblem(abilities, ["a", "b"], { flying: "a", haste: "b", ward: "b" }),
    ).toBeNull();
  });

  it("refuses a target with nothing, an ability given to no target, and too many targets", () => {
    expect(
      keywordDivisionProblem(abilities, ["a", "b"], { flying: "a", haste: "a", ward: "a" }),
    ).toBe("Give each target at least one");
    expect(keywordDivisionProblem(abilities, ["a"], { flying: "a", haste: "a" })).toBe(
      "Give ward to a target",
    );
    expect(keywordDivisionProblem(abilities.slice(0, 1), ["a", "b"], { flying: "a" })).toMatch(
      /^Only 1 keyword ability/,
    );
  });
});
