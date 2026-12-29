import { describe, it, expect } from "vitest";

import { autopassDecision, autopassStop, type AutopassGates } from "./autopassDecision";
import { loopCycleRunning, loopCycleText } from "./priority";
import type { GameView, LoopCycleView } from "./protocol";

// loopCycle.test.ts — ADR 0253 (#10139): the client's half of the
// server's loop detector. A mandatory loop that ends is passed through
// by everyone, with the hold toggle and a pinned stop as the overrides;
// the dock names each kind of detected loop.

function gates(overrides: Partial<AutopassGates> = {}): AutopassGates {
  return {
    viewerHasPriority: true,
    tableBusy: false,
    hasPendingChoice: false,
    owesBlockDecision: false,
    owesAttackRequirement: false,
    owesFreeCast: false,
    loopSuspended: false,
    step: "precombat_main",
    autopassToggle: false,
    viewerIsActive: false,
    manualStop: false,
    passMode: "careful",
    stackEmpty: false,
    holdPriority: false,
    autoPassOwnStack: true,
    ownsEveryStackItem: false,
    stepStop: true,
    stepStopsOnlyWhenCanAct: false,
    hasResponse: true,
    hasPlay: true,
    engineMayMissMana: false,
    combatWindow: false,
    oppEndWindow: false,
    bluffCounter: false,
    bluffInstant: false,
    bluffManual: false,
    ...overrides,
  };
}

function snap(cycle: LoopCycleView | undefined): GameView {
  return {
    seats: [
      { id: "me", name: "Luke" },
      { id: "ann", name: "Ann" },
    ],
    loop_cycle: cycle,
  } as unknown as GameView;
}

describe("a running mandatory loop (ADR 0253)", () => {
  it("passes through an opponent's trigger the viewer could answer, in Careful", () => {
    expect(autopassDecision(gates())).toBe("hold");
    expect(autopassDecision(gates({ loopRunning: true }))).toBe("pass");
  });

  it("passes in Manual too: nobody has a choice in the loop", () => {
    expect(autopassDecision(gates({ loopRunning: true, passMode: "manual" }))).toBe("pass");
  });

  it("keeps the cursor under the hold toggle or a pinned stop", () => {
    expect(autopassStop(gates({ loopRunning: true, holdPriority: true }))).toBe("hold-on");
    expect(autopassStop(gates({ loopRunning: true, manualStop: true }))).toBe("pin");
  });

  it("never out-votes an open prompt or the breaker's pause", () => {
    expect(autopassStop(gates({ loopRunning: true, hasPendingChoice: true }))).toBe("prompt");
    expect(autopassStop(gates({ loopRunning: true, loopSuspended: true }))).toBe("loop");
  });

  it("is read off loop_cycle.outcome", () => {
    expect(loopCycleRunning(snap(undefined))).toBe(false);
    expect(loopCycleRunning(snap({ kind: "mandatory", outcome: "runs", iterations: 3 }))).toBe(
      true,
    );
    expect(loopCycleRunning(snap({ kind: "mandatory", outcome: "draw", iterations: 3 }))).toBe(
      false,
    );
    expect(loopCycleRunning(snap({ kind: "optional", outcome: "proposal", iterations: 3 }))).toBe(
      false,
    );
  });
});

describe("loopCycleText", () => {
  const base = { name: "Sanguine Bond ⇄ Exquisite Blood", iterations: 3, controller: "me" };

  it("is empty with no loop", () => {
    expect(loopCycleText(snap(undefined), "me")).toBe("");
  });

  it("warns that one more time round is a draw", () => {
    const t = loopCycleText(snap({ ...base, kind: "mandatory", outcome: "draw" }), "ann");
    expect(t).toContain("3 times unchanged");
    expect(t).toContain("the game is a draw");
  });

  it("says a running loop passes for everyone, with its net change", () => {
    const t = loopCycleText(
      snap({ ...base, kind: "mandatory", outcome: "runs", net: "Ann: life -1; Luke: life +1" }),
      "ann",
    );
    expect(t).toContain("Passing for everyone until it ends");
    expect(t).toContain("Each time: Ann: life -1; Luke: life +1.");
  });

  it("tells the controller of an optional loop the shortcut is coming, and the others who it is", () => {
    const cycle: LoopCycleView = {
      ...base,
      name: "Kiki-Jiki ⇄ Zealous Conscripts",
      kind: "optional",
      outcome: "proposal",
    };
    expect(loopCycleText(snap(cycle), "me")).toContain(
      "You have repeated Kiki-Jiki ⇄ Zealous Conscripts 3 times",
    );
    expect(loopCycleText(snap(cycle), "ann")).toContain(
      "Luke is repeating Kiki-Jiki ⇄ Zealous Conscripts",
    );
  });
});
