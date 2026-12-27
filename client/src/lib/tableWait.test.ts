// tableWait.test.ts — #8786: who the table is waiting for while a prompt
// that holds it is open. Public state only.

import { describe, expect, it } from "vitest";

import { passHint } from "./dockHint";
import type { CardView, GameView } from "./protocol";
import { tableHeld, tableWaitLine, tableWaitShort } from "./tableWait";
import { dockTestView } from "./test/dockView";

const sphinx = { instance_id: "sphinx", name: "Consecrated Sphinx" } as CardView;

const prompt = (over: Record<string, unknown> = {}) => ({
  id: "c1",
  kind: "trigger_prompt",
  chooser: "opp",
  from_player: "opp",
  count: 1,
  source: "sphinx",
  blocks_table: true,
  ...over,
});

const view = (choices: unknown[], over: Partial<GameView> = {}): GameView =>
  dockTestView({
    battlefield: { kind: "battlefield", count: 1, cards: [sphinx] } as GameView["battlefield"],
    pending_choices: choices as GameView["pending_choices"],
    ...over,
  });

describe("tableWait (#8786)", () => {
  it("names who is answering, and what", () => {
    const v = view([prompt()]);
    expect(tableHeld(v)).toBe(true);
    expect(tableWaitLine(v)).toBe("waiting for Opp to answer Consecrated Sphinx");
    expect(tableWaitShort(v, "me")).toBe("waiting for Opp");
    expect(tableWaitShort(v, "opp")).toBe("waiting for you");
  });

  it("is quiet for a prompt play goes on around, and with none open", () => {
    const tax = view([prompt({ kind: "pay_unless", blocks_table: undefined })]);
    expect(tableHeld(tax)).toBe(false);
    expect(tableWaitLine(tax)).toBe("");
    expect(tableWaitShort(tax, "me")).toBe("");
    expect(tableHeld(view([]))).toBe(false);
    expect(tableWaitLine(null)).toBe("");
  });

  it("names a resolving spell from the stack", () => {
    const v = view([prompt({ source: "loot" })], {
      stack: {
        kind: "stack",
        count: 1,
        cards: [{ instance_id: "loot", name: "Faithless Looting" }],
      } as unknown as GameView["stack"],
    });
    expect(tableWaitLine(v)).toBe("waiting for Opp to answer Faithless Looting");
  });

  it("says only that they choose when the source is private, unknown or not one card", () => {
    const line = "waiting for Opp to choose";
    expect(tableWaitLine(view([prompt({ private_text: true })]))).toBe(line);
    expect(tableWaitLine(view([prompt({ source: undefined })]))).toBe(line);
    expect(tableWaitLine(view([prompt(), prompt({ id: "c2", source: "other" })]))).toBe(line);
  });

  it("names each seat once when several answer", () => {
    const v = view([prompt(), prompt({ id: "c2" }), prompt({ id: "c3", chooser: "me" })]);
    expect(tableWaitLine(v)).toBe("waiting for Me and Opp to answer Consecrated Sphinx");
    expect(tableWaitShort(v, "me")).toBe("waiting for you");
  });

  it("says what a damage assignment and a cleanup discard are", () => {
    expect(tableWaitLine(view([prompt({ kind: "damage_assignment" })]))).toBe(
      "waiting for Opp to assign combat damage",
    );
    const cleanup = view([], { discard_pending: { opp: 7, me: 0 } });
    expect(tableWaitLine(cleanup)).toBe("waiting for Opp to discard");
    // Nobody has priority at cleanup, so there is no pass to hold back.
    expect(tableHeld(cleanup)).toBe(false);
  });

  it("is the dock's line, with priority or without", () => {
    const v = view([prompt()]);
    expect(passHint(v, true)).toBe("waiting for Opp to answer Consecrated Sphinx");
    expect(passHint(v, false)).toBe("waiting for Opp to answer Consecrated Sphinx");
  });
});
