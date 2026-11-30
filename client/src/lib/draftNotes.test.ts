import { describe, expect, it } from "vitest";
import { draftNotesText } from "./draftNotes";

describe("draftNotesText", () => {
  it("reads each kind of note as a short phrase", () => {
    expect(
      draftNotesText([
        { card: "Garbage Fire", kind: "number", number: 4 },
        { card: "Cogwork Tracker", kind: "player", seat: 2 },
        { card: "Aether Searcher", kind: "name", name: "Lore Seeker" },
        { card: "Cogwork Grinder", kind: "removed" },
      ]),
    ).toBe(
      "Garbage Fire 4; Cogwork Tracker: seat 3; Aether Searcher: Lore Seeker; Cogwork Grinder: removed a card face down",
    );
  });
});
