import { describe, expect, it } from "vitest";

import { aboutPlayerName, withAboutPlayer } from "./triggerAbout";

const seats = [
  { id: "a", name: "Ada" },
  { id: "b", name: "Bo" },
];

describe("a trigger that is for one player of the team (#9448)", () => {
  it("names the player after the label", () => {
    expect(withAboutPlayer("Ghirapur Orrery", "b", seats)).toBe("Ghirapur Orrery (for Bo)");
  });

  it("leaves every other label alone", () => {
    expect(withAboutPlayer("Ghirapur Orrery", undefined, seats)).toBe("Ghirapur Orrery");
    expect(withAboutPlayer("Ghirapur Orrery", "gone", seats)).toBe("Ghirapur Orrery");
    expect(aboutPlayerName(undefined, seats)).toBeNull();
  });
});
