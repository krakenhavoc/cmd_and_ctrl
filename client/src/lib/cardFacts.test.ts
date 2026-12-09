import { describe, expect, it } from "vitest";
import {
  cardFactsManaCost,
  cardFactsProblem,
  cardFactsSymbolName,
  cardFactsWord,
  emptyCardFacts,
} from "./cardFacts";

describe("cardFacts (S11-15, The Fact Checker)", () => {
  it("spells the four parts the server parses", () => {
    const f = {
      symbols: ["1", "W", "U"],
      typeLine: "Legendary Creature — Human Wizard",
      power: 3,
      toughness: 3,
    };
    expect(cardFactsWord(f)).toBe("{1}{W}{U} | Legendary Creature — Human Wizard | 3 | 3");
  });

  it("says none for no mana cost and no power or toughness", () => {
    const f = { ...emptyCardFacts(), typeLine: "Basic Land — Forest" };
    expect(cardFactsManaCost(f.symbols)).toBe("none");
    expect(cardFactsWord(f)).toBe("none | Basic Land — Forest | none | none");
  });

  it("needs a type line and whole numbers", () => {
    expect(cardFactsProblem(emptyCardFacts())).toBe("Pick a type line.");
    expect(cardFactsProblem({ ...emptyCardFacts(), typeLine: "Instant", power: 1.5 })).toMatch(
      /power/,
    );
    expect(
      cardFactsProblem({ ...emptyCardFacts(), typeLine: "Instant", power: -1, toughness: 1 }),
    ).toBe(undefined);
  });

  it("names symbols in words", () => {
    expect(cardFactsSymbolName("W/U")).toBe("white or blue");
    expect(cardFactsSymbolName("B/P")).toBe("Phyrexian black");
    expect(cardFactsSymbolName("2/G")).toBe("2 or green");
  });
});
