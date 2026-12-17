// loneMode.test.ts — #6805: which mode_pick prompts answer themselves.
import { describe, expect, it } from "vitest";
import { loneMode } from "./loneMode";
import type { PendingChoiceView } from "./protocol";

const one = {
  id: "c1",
  kind: "mode_pick",
  mode_options: ["Create a 2/2 black Zombie Druid creature token."],
  mode_indexes: [2],
  mode_min: 1,
  mode_max: 1,
} as unknown as PendingChoiceView;

describe("loneMode", () => {
  it("answers a choose-one prompt with one choosable bullet", () => {
    expect(loneMode(one)).toBe(2);
    // mode_max absent reads as 1.
    expect(loneMode({ ...one, mode_max: undefined })).toBe(2);
  });

  it("asks when there is a real choice", () => {
    const two = { ...one, mode_options: ["a", "b"], mode_indexes: [0, 2] };
    expect(loneMode(two)).toBeNull();
    // "Choose up to one": none is an answer too (mode_min omitted).
    expect(loneMode({ ...one, mode_min: undefined })).toBeNull();
    expect(loneMode({ ...one, mode_max: 2 })).toBeNull();
    expect(loneMode({ ...one, mode_repeatable: true })).toBeNull();
    expect(loneMode({ ...one, mode_chosen_for: "p2" })).toBeNull();
  });

  it("ignores other prompts", () => {
    expect(loneMode(null)).toBeNull();
    expect(loneMode({ ...one, kind: "pick_target" } as PendingChoiceView)).toBeNull();
    expect(loneMode({ ...one, mode_indexes: [] })).toBeNull();
  });
});
