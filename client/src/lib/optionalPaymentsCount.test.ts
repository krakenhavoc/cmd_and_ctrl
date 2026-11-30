import { describe, it, expect } from "vitest";

import { stepsFor } from "./targeting";
import type { LegalTargetsView } from "./protocol";

// #5634, Primitive Justice: "you may pay {1}{R} and/or {1}{G} any number
// of times ... destroy another target artifact" for each payment.
describe("count_from_optional_payments", () => {
  const clause = {
    min: 1,
    max: 1,
    count_from_optional_payments: true,
    cards: ["a", "b", "c"],
  } as LegalTargetsView;
  it("asks for one target unpaid", () => {
    const [step] = stepsFor("permanent", clause, undefined, -1, { optionalCosts: [] });
    expect(step.min).toBe(1);
    expect(step.max).toBe(1);
  });
  it("asks for one more per payment of either cost", () => {
    const [step] = stepsFor("permanent", clause, undefined, -1, { optionalCosts: [0, 1, 1] });
    expect(step.min).toBe(4);
    expect(step.max).toBe(4);
  });
});
