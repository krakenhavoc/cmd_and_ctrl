import { describe, expect, it } from "vitest";
import {
  emperorLayoutFits,
  emperorLayoutSummary,
  fitEmperorTeams,
  isDefaultEmperorLayout,
} from "./emperorLayout";

// #9491 (ADR 0250 §12): the layouts the server builds, up to ten seats.
describe("emperorLayout", () => {
  it("fits teams of three to five, two or three of them, at most ten seats", () => {
    expect(emperorLayoutFits(3, 2)).toBe(true);
    expect(emperorLayoutFits(4, 2)).toBe(true);
    expect(emperorLayoutFits(5, 2)).toBe(true);
    expect(emperorLayoutFits(3, 3)).toBe(true);
    expect(emperorLayoutFits(4, 3)).toBe(false);
    expect(emperorLayoutFits(2, 2)).toBe(false);
    expect(emperorLayoutFits(6, 2)).toBe(false);
  });
  it("keeps the team count that still fits", () => {
    expect(fitEmperorTeams(3, 3)).toBe(3);
    expect(fitEmperorTeams(4, 3)).toBe(2);
    expect(fitEmperorTeams(5, 2)).toBe(2);
  });
  it("names the default and reads a layout out", () => {
    expect(isDefaultEmperorLayout(3, 2)).toBe(true);
    expect(isDefaultEmperorLayout(4, 2)).toBe(false);
    expect(emperorLayoutSummary(4, 2)).toBe("eight seats, two teams of four");
    expect(emperorLayoutSummary(3, 3)).toBe("nine seats, three teams of three");
    expect(emperorLayoutSummary(5, 2)).toBe("ten seats, two teams of five");
  });
});
