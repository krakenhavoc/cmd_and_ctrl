// #6097 — the "choose a creature card name" picker's logic (Psychic Paper).

import { describe, it, expect } from "vitest";

import { creatureNameAnswer, plainNameAnswer, creatureNameRows } from "./creatureCardName";

describe("creatureNameRows", () => {
  const suggestions = ["Serra Angel", "Grizzly Bears", "Angel of Sanctions"];

  it("lists the suggestions before anything is typed", () => {
    expect(creatureNameRows(suggestions, ["Ignored"], "")).toEqual(suggestions);
  });

  it("filters the suggestions, prefix matches first, then adds new search results", () => {
    expect(creatureNameRows(suggestions, ["Angelic Page", "serra angel"], "angel")).toEqual([
      "Angel of Sanctions",
      "Serra Angel",
      "Angelic Page",
    ]);
  });

  it("does not use search results below the minimum query", () => {
    expect(creatureNameRows(suggestions, ["Grim Lavamancer"], "g")).toEqual([
      "Grizzly Bears",
      "Serra Angel",
      "Angel of Sanctions",
    ]);
  });
});

describe("creatureNameAnswer", () => {
  it("takes the listed name the typing spells, in its listed spelling", () => {
    expect(creatureNameAnswer("  grizzly BEARS ", ["Grizzly Bears", "Grizzled Outrider"])).toBe(
      "Grizzly Bears",
    );
  });

  it("takes the only listed name", () => {
    expect(creatureNameAnswer("grizz", ["Grizzly Bears"])).toBe("Grizzly Bears");
  });

  it("takes nothing that is not listed, or ambiguous, or empty", () => {
    expect(creatureNameAnswer("Lightning Bolt", [])).toBeUndefined();
    expect(creatureNameAnswer("griz", ["Grizzly Bears", "Grizzled Outrider"])).toBeUndefined();
    expect(creatureNameAnswer("  ", ["Grizzly Bears"])).toBeUndefined();
  });
});

describe("plainNameAnswer (#8784)", () => {
  const options = ["Lim-Dûl's Vault", "Sol Ring"];

  it("sends a listed name as listed", () => {
    expect(plainNameAnswer("lim-dul’s vault ", options)).toBe("Lim-Dûl's Vault");
  });

  it("sends any other name as typed, with a plain apostrophe", () => {
    expect(plainNameAnswer(" Atraxa, Praetors’ Voice ", options)).toBe("Atraxa, Praetors' Voice");
    expect(plainNameAnswer("sol", options)).toBe("sol");
    expect(plainNameAnswer("  ", options)).toBe("");
  });
});
