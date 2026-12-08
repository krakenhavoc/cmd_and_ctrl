import { describe, expect, it } from "vitest";
import { abilityBlightMaxX, abilityMaxX, suggestedAbilityX } from "./abilityX";
import type { ActivatedAbilityView } from "./protocol";

// S9-12: "Blight X, Return this enchantment to its owner's hand: ... X
// can't be greater than the greatest toughness among creatures you
// control" (Blighted Nightmare). The X picker is held under the server's
// `blight_x_max` and opens on it.

const row = (over: Partial<ActivatedAbilityView>): ActivatedAbilityView =>
  ({ index: 0, label: "Blight X", demands_x: true, ...over }) as ActivatedAbilityView;

describe("Blight X on an activated ability", () => {
  it("caps X at the greatest toughness the server ships", () => {
    const a = row({ blight_x: true, blight_x_max: 3 });
    expect(abilityBlightMaxX(a)).toBe(3);
    expect(abilityMaxX(a, 10, 0)).toBe(3);
    expect(suggestedAbilityX(a, 10)).toBe(3);
  });

  it("is 0 with no creature, and absent for every other ability", () => {
    expect(abilityBlightMaxX(row({ blight_x: true }))).toBe(0);
    expect(abilityBlightMaxX(row({}))).toBeUndefined();
  });
});
