import { describe, expect, it } from "vitest";
import { refusalLines } from "./deckRefusals";

describe("refusalLines", () => {
  it("shows a repeated refusal once (#9203)", () => {
    const v = { card: "Black Lotus", message: '"Black Lotus" is banned in Commander: take it out' };
    expect(refusalLines([v, { ...v }])).toEqual([v.message]);
  });

  it("names the card when the message does not", () => {
    expect(refusalLines([{ card: "Sol Ring", message: "not here" }])).toEqual([
      "Sol Ring: not here",
    ]);
  });

  it("leaves out a line that repeats the headline", () => {
    const said = "The deck site did not answer.";
    expect(refusalLines([{ card: "https://x", message: said }], said)).toEqual([]);
  });
});
