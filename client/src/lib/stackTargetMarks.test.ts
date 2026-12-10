// stackTargetMarks.test.ts — #6530: what the stack and the waiting
// triggers already target, for the board's Targeted chip.

import { describe, it, expect } from "vitest";

import { joinNames, stackTargetMarks } from "./stackTargetMarks";
import { L } from "./labels";
import type { GameView, StackItemView } from "./protocol";

const agent = { instance_id: "agent", name: "Agent of Treachery" };
const artist = { instance_id: "artist", name: "Blood Artist" };

function item(over: Partial<StackItemView>): StackItemView {
  return {
    id: "i",
    kind: "triggered",
    controller: "me",
    source_card_id: "agent",
    ...over,
  } as StackItemView;
}

function view(over: Partial<GameView>): GameView {
  return {
    battlefield: { cards: [agent, artist] },
    stack: { cards: [] },
    seats: [],
    ...over,
  } as unknown as GameView;
}

describe("stackTargetMarks", () => {
  it("names the waiting trigger that already targets a permanent (the doubled Agent)", () => {
    const marks = stackTargetMarks(
      view({ pending_triggers: [item({ targets: [{ kind: "card", id: "bear" }] })] }),
    );
    expect(marks.get("bear")).toEqual(["Agent of Treachery"]);
  });

  it("reads the stack and the waiting triggers, each name once, players too", () => {
    const marks = stackTargetMarks(
      view({
        stack_items: [
          item({ id: "s1", source_card_id: "artist", targets: [{ kind: "player", id: "bob" }] }),
          item({ id: "s2", source_card_id: "artist", targets: [{ kind: "player", id: "bob" }] }),
        ],
        pending_triggers: [item({ id: "p1", targets: [{ kind: "player", id: "bob" }] })],
      }),
    );
    expect(marks.get("bob")).toEqual(["Blood Artist", "Agent of Treachery"]);
  });

  it("falls back to the label's source part, and leaves out self, none and the item's own source", () => {
    const marks = stackTargetMarks(
      view({
        stack_items: [
          item({
            source_card_id: "hidden",
            label: "Mystery Card — destroy target creature",
            targets: [{ kind: "card", id: "elf" }, { kind: "self" }, { kind: "none" }],
          }),
          item({ source_card_id: "agent", targets: [{ kind: "card", id: "agent" }] }),
        ],
      }),
    );
    expect(marks.get("elf")).toEqual(["Mystery Card"]);
    expect(marks.has("agent")).toBe(false);
    expect(marks.size).toBe(1);
  });

  it("is empty with nothing on the stack", () => {
    expect(stackTargetMarks(view({})).size).toBe(0);
  });
});

describe("the chip's names", () => {
  it("joins names in prose", () => {
    expect(joinNames(["A"])).toBe("A");
    expect(joinNames(["A", "B"])).toBe("A and B");
    expect(joinNames(["A", "B", "C"])).toBe("A, B and C");
  });

  it("labels the chips from the registry", () => {
    expect(L.stackTargetedBy("Agent of Treachery")).toBe("already targeted by Agent of Treachery");
    expect(L.detainedBy("Lavinia of the Tenth")).toBe("detained by Lavinia of the Tenth");
  });
});
