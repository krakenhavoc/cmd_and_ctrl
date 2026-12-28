// #9322: at a table with shared team turns both teammates are active
// players (CR 805.4a), so everything the browser asks of "your turn" is
// true for the second player too. An Emperor table has teams and separate
// turns (CR 809.4), and a free-for-all none: there it is the active seat.

import { describe, expect, it } from "vitest";

import { attackTargetsOwed } from "./attackHandoff";
import { permanentAttackTargets } from "./attackTargets";
import { autopassDecision } from "./autopassDecision";
import { isResponseWindowFor } from "./considering";
import { passHint, primaryTitle } from "./dockHint";
import { mayClearCombat } from "./contextMenu.logic";
import { decideReflow, legalDefenderIDs } from "./expansion";
import { atViewersSecondTurn } from "./hints/tableWhen";
import { hasDeclaredAttackers, owesAttackRequirement } from "./priority";
import type { GameView, LegalMoveView, TurnView } from "./protocol";
import { frameLabel } from "./replay";
import { inSorceryWindow, keyWindow } from "./responseWindow";
import { gatesFor } from "./test/autopassGates";
import { teamView } from "./test/teamView";
import { canActivateSorcerySpeedAbility } from "./timing";
import { nextTurnLine } from "./turn";
import { activeSeatIDs, isActivePlayer } from "./turnSeats";

const move = (kind: string): LegalMoveView =>
  ({ type: kind, kind, player: "ben", label: kind }) as LegalMoveView;

// Ann and Ben's turn with Ben, the second player, holding priority.
function benHolds(turn: Partial<TurnView>, kinds: string[], kind: Table = "2hg"): GameView {
  return teamView(kind, { priority_holder: 1, ...turn }, {
    legal_moves: ["pass", ...kinds].map(move),
  } as Partial<GameView>);
}
type Table = Parameters<typeof teamView>[0];

const verdict = (v: GameView, toggle = false) =>
  autopassDecision({ ...gatesFor(v, "ben"), autopassToggle: toggle });

describe("whose turn it is", () => {
  it("is both teammates' under shared team turns", () => {
    const v = teamView("2hg");
    expect(["ann", "ben", "cy", "dee"].filter((id) => isActivePlayer(v, id))).toEqual([
      "ann",
      "ben",
    ]);
    expect([...activeSeatIDs(v)]).toEqual(["ann", "ben"]);
  });

  it("is the active seat's alone at an Emperor or a free-for-all table", () => {
    for (const kind of ["emperor", "ffa"] as const) {
      const v = teamView(kind);
      expect([...activeSeatIDs(v)]).toEqual(["ann"]);
      expect(isActivePlayer(v, "ben")).toBe(false);
    }
  });

  it("is nobody's without a player, a view or a turn", () => {
    expect(isActivePlayer(teamView("2hg"), null)).toBe(false);
    expect(isActivePlayer(null, "ann")).toBe(false);
    expect(isActivePlayer({ seats: [] } as unknown as GameView, "ann")).toBe(false);
  });
});

describe("auto-pass for a team's second player, on default settings", () => {
  for (const [step, kind] of [
    ["precombat_main", "land"],
    ["postcombat_main", "land"],
    ["precombat_main", "cast"],
    ["declare_attackers", "attack"],
  ] as const) {
    it(`holds ${step} with a ${kind} to make`, () => {
      expect(verdict(benHolds({ step }, [kind]))).toBe("hold");
    });
  }

  it("still passes a step of the shared turn with nothing to do", () => {
    expect(verdict(benHolds({ step: "precombat_main" }, []))).toBe("pass");
    expect(verdict(benHolds({ step: "upkeep" }, []))).toBe("pass");
  });

  it("ends Skip to my turn at the shared turn's main phase", () => {
    expect(verdict(benHolds({ step: "precombat_main" }, ["land"]), true)).toBe("clear-toggle");
    const theirs = benHolds({ step: "precombat_main", active_seat: 2, active_team: 2 }, []);
    expect(verdict(theirs, true)).toBe("pass");
  });

  it("does not read the shared end step as an opponent's", () => {
    expect(keyWindow(teamView("2hg", { step: "end" }), "ben").oppEnd).toBe(false);
    expect(keyWindow(teamView("2hg", { step: "end" }), "cy").oppEnd).toBe(true);
  });

  it("passes another player's turn at an Emperor and a free-for-all table as before", () => {
    for (const kind of ["emperor", "ffa"] as const) {
      expect(verdict(benHolds({ step: "precombat_main" }, ["land"], kind))).toBe("pass");
      expect(verdict(benHolds({ step: "precombat_main" }, [], kind), true)).toBe("pass");
      expect(keyWindow(teamView(kind, { step: "end" }), "ben").oppEnd).toBe(true);
    }
  });
});

describe("the second player's own turn elsewhere", () => {
  it("opens the sorcery window", () => {
    const v = benHolds({ step: "precombat_main" }, []);
    expect(inSorceryWindow(v, "ben")).toBe(true);
    expect(canActivateSorcerySpeedAbility(v, "ben").legal).toBe(true);
    expect(canActivateSorcerySpeedAbility(benHolds({}, [], "emperor"), "ben").reason).toBe(
      "Not your turn",
    );
  });

  it("offers attack targets and keeps the review window after an attack", () => {
    const v = benHolds(
      {
        step: "declare_attackers",
        attack_targets: [
          { kind: "player", id: "cy" },
          { kind: "planeswalker", id: "pw" },
        ],
      },
      [],
    );
    v.battlefield.cards = [
      { instance_id: "c1", controller: "ben", attacking_target: "cy", must_attack: true },
    ] as never;
    expect([...legalDefenderIDs(v, "ben")]).toEqual(["cy"]);
    expect(permanentAttackTargets(v, "ben").map((t) => t.id)).toEqual(["pw"]);
    expect(hasDeclaredAttackers(v, "ben")).toBe(true);
    expect(owesAttackRequirement(v, "ben")).toBe(true);
    expect(mayClearCombat({ ...v, turn: { ...v.turn, priority_holder: 2 } }, "ben", false)).toBe(
      true,
    );
  });

  // #9438: once both have declared, each gets priority over the attack, and
  // the review window (#599) has nothing left to take back.
  it("passes a declared team attack with nothing to do, for either player", () => {
    const at = (me: "ann" | "ben", turn: Partial<TurnView>, blocked: boolean) => {
      const v = benHolds(
        { step: "declare_attackers", priority_holder: me === "ann" ? 0 : 1, ...turn },
        [],
      );
      v.battlefield.cards = [
        { instance_id: "c1", controller: "ann", attacking_target: "cy" },
        { instance_id: "c2", controller: "ben", attacking_target: "cy" },
      ] as never;
      v.seats = v.seats.map((s) => (blocked ? { ...s, undo_blocked: "not_yours" as const } : s));
      return autopassDecision(gatesFor(v, me));
    };
    const over = { team_attack_declared: true };
    for (const me of ["ann", "ben"] as const) {
      expect(at(me, over, true)).toBe("pass");
      // Still theirs to take back, or not finished: they get to look at it.
      expect(at(me, over, false)).toBe("hold");
      expect(at(me, {}, true)).toBe("hold");
    }
  });

  it("holds a declared team attack for a response or a stop", () => {
    const v = benHolds({ step: "declare_attackers", team_attack_declared: true }, []);
    v.battlefield.cards = [
      { instance_id: "c1", controller: "ben", attacking_target: "cy" },
    ] as never;
    v.seats = v.seats.map((s) => ({ ...s, undo_blocked: "not_yours" as const }));
    const gates = gatesFor(v, "ben");
    expect(autopassDecision(gates)).toBe("pass");
    expect(autopassDecision({ ...gates, hasResponse: true })).toBe("hold");
    expect(autopassDecision({ ...gates, manualStop: true })).toBe("hold");
    expect(autopassDecision({ ...gates, stepStopsOnlyWhenCanAct: false })).toBe("hold");
    expect(autopassDecision({ ...gates, autopassToggle: true, hasResponse: true })).toBe("pass");
  });

  it("is not a considered response while they act in their own main phase", () => {
    expect(isResponseWindowFor(benHolds({ step: "precombat_main" }, []), 1)).toBe(false);
    expect(isResponseWindowFor(benHolds({ step: "precombat_main" }, [], "emperor"), 1)).toBe(true);
  });

  it("leaves a chosen attack's targets with the active seat, as the engine does", () => {
    const v = teamView("2hg", { step: "declare_attackers" }, {
      attack_handoff: { stage: "targets", declarer: "cy" },
    } as Partial<GameView>);
    expect(attackTargetsOwed(v, "ann")).toBe(true);
    expect(attackTargetsOwed(v, "ben")).toBe(false);
  });

  it("counts the shared turn as the second player's second turn", () => {
    const at = (kind: Table) =>
      atViewersSecondTurn({ view: teamView(kind, { number: 2 }), viewerID: "ben" } as never);
    expect(at("2hg")).toBe(true);
    expect(at("ffa")).toBe(false);
  });
});

describe("what the dock says a pass does", () => {
  it("names the teammate the first player hands priority to", () => {
    const at = (step: string, kind: Table = "2hg", holder = 0) =>
      teamView(kind, { step, priority_holder: holder });
    expect(passHint(at("precombat_main"), true)).toBe("passing hands priority to Ben");
    expect(passHint(at("end"), true)).toBe("passing hands priority to Ben");
    expect(passHint(at("declare_attackers"), true, 1)).toBe("attacking hands priority to Ben");
    // Their teammate has declared too: only the step is left (#9438).
    const over = teamView("2hg", { step: "declare_attackers", team_attack_declared: true });
    over.battlefield.cards = [
      { instance_id: "c1", controller: "ben", attacking_target: "cy" },
    ] as never;
    expect(passHint(over, true)).toBe("passing moves to Declare Blockers");
    // The second player's pass, and a spell on the stack, read as before.
    expect(passHint(at("precombat_main", "2hg", 1), true)).toBe("passing moves to Begin Combat");
    for (const kind of ["emperor", "ffa"] as const) {
      expect(passHint(at("precombat_main", kind), true)).toBe("passing moves to Begin Combat");
      expect(passHint(at("declare_attackers", kind), true, 1)).toBe(
        "attacking moves to Declare Blockers",
      );
    }
  });

  it("names no teammate when the turn order is reversed", () => {
    const v = teamView("2hg", { step: "precombat_main", turn_order_reversed: true });
    expect(passHint(v, true)).toBe("passing moves to Begin Combat");
  });

  it("does not say the first player's No attacks skips combat", () => {
    const v = teamView("2hg", { step: "declare_attackers" });
    expect(primaryTitle("noAttacks", v)).toBe("attack with nothing — Ben may attack next");
    const ben = teamView("2hg", { step: "declare_attackers", priority_holder: 1 });
    for (const other of [ben, teamView("ffa"), teamView("emperor")]) {
      expect(primaryTitle("noAttacks", other)).toBe(
        "attack with nothing and skip the rest of combat",
      );
    }
  });
});

describe("what names the turn", () => {
  it("names both teammates in the replay's frame label", () => {
    expect(frameLabel({ seq: 7, game: teamView("2hg") })).toBe(
      "T1 · Ann & Ben · precombat_main · seq 7",
    );
    expect(frameLabel({ seq: 7, game: teamView("emperor") })).toContain("T1 · Ann · ");
  });

  it("names the team that is next, and never a teammate as skipped", () => {
    const { turn, seats } = teamView("2hg", { next_seat: 2, extra_turns: [2] });
    expect(nextTurnLine(turn, seats)).toBe("Next: Cy & Dee (extra)");
    const owes = seats.map((s) => (s.seat === 1 ? { ...s, turn_skips: 1 } : s));
    expect(nextTurnLine({ ...turn, extra_turns: [] }, owes)).toBeNull();
    const skip = seats.map((s) => (s.seat >= 2 ? { ...s, turn_skips: 1 } : s));
    expect(nextTurnLine({ ...turn, extra_turns: [], next_seat: 0 }, skip)).toBe(
      "Next: Ann & Ben (skips Cy & Dee)",
    );
  });
});

it("the reflow gives both opponents on their shared turn a full board", () => {
  const seat = (id: string, isActiveSeat: boolean) => ({ id, isActiveSeat, needsBoard: false });
  const r = decideReflow([seat("cy", true), seat("dee", true), seat("ben", false)], {
    style: "reflow",
    expandActivePlayer: true,
    opponentsShareRow: true,
    spectator: false,
  });
  expect(r?.evenSplit).toBe(true);
  expect([...(r?.avatarSeatIDs ?? [])]).toEqual(["ben"]);
});
