import { describe, it, expect, beforeEach } from "vitest";

import {
  autopassSuspended,
  blockDeclarationPending,
  combatWindowHeld,
  hasDeclaredAttackers,
  holdCombatWindow,
  loopNoticeText,
  owesAttackRequirement,
  owesFreeCast,
  owesMiracleCast,
  owesBlockDecision,
  _resetCacheForTests,
} from "./priority";
import { ALL_RESPONSES, hasPlay } from "./responseWindow";
import type {
  CardView,
  GameView,
  LegalMoveView,
  PlayerView,
  StackItemView,
  TurnView,
  ZoneView,
} from "./protocol";

// Fixture helpers mirror the shape used in timing.test.ts. Kept
// local rather than exported because they'd otherwise ship in the
// prod bundle.
function emptyZone(kind: string, owner = ""): ZoneView {
  return { kind, owner, count: 0, cards: [] };
}

function turn(opts: Partial<TurnView> = {}): TurnView {
  return {
    seq: 1,
    number: 1,
    active_seat: 0,
    priority_holder: 0,
    phase: "precombat_main",
    step: "precombat_main",
    ...opts,
  };
}

function seat(id: string, idx: number): PlayerView {
  return {
    id,
    name: `seat ${idx}`,
    seat: idx,
    life: 40,
    library: emptyZone("library", id),
    hand: emptyZone("hand", id),
    graveyard: emptyZone("graveyard", id),
    command: emptyZone("command", id),
    commander_damage: {},
    life_history: [],
  };
}

function card(name: string, type: string, extras: Partial<CardView> = {}): CardView {
  return {
    instance_id: `c-${name}`,
    name,
    owner: "p0",
    controller: "p0",
    type_line: type,
    ...extras,
  };
}

interface SnapOpts {
  step?: string;
  activeSeat?: number;
  priorityHolder?: number;
  splitSecond?: boolean;
  stackItems?: StackItemView[];
  battlefield?: CardView[];
  hand?: CardView[];
  command?: CardView[];
  // S31: the seat's enumerated move list, which is now the whole
  // input to hasPlay. Absent means the server said
  // nothing — a distinct state from "enumerated, nothing to do".
  moves?: LegalMoveView[];
}

// pass / play are the two move shapes these tests care about: a list
// holding only `pass` means "yield is all you can do", and anything
// else means the window is live.
const pass: LegalMoveView = {
  type: "pass_priority",
  player: "p0",
  kind: "pass",
  label: "Pass priority",
};

function play(kind: LegalMoveView["kind"], source = "c-something"): LegalMoveView {
  return { type: "cast_spell", player: "p0", kind, label: `${kind} ${source}`, source };
}

function snap(o: SnapOpts = {}): GameView {
  const seats = [seat("p0", 0), seat("p1", 1)];
  if (o.hand) seats[0].hand = { ...emptyZone("hand", "p0"), cards: o.hand, count: o.hand.length };
  if (o.command)
    seats[0].command = {
      ...emptyZone("command", "p0"),
      cards: o.command,
      count: o.command.length,
    };
  return {
    id: "g",
    state: "active",
    seats,
    battlefield: { ...emptyZone("battlefield"), cards: o.battlefield ?? [] },
    stack: emptyZone("stack"),
    exile: emptyZone("exile"),
    turn: turn({
      step: o.step ?? "precombat_main",
      active_seat: o.activeSeat ?? 0,
      priority_holder: o.priorityHolder ?? 0,
    }),
    mulligans_open: false,
    stack_items: o.stackItems ?? [],
    split_second_active: o.splitSecond ?? false,
    legal_moves: o.moves,
  };
}

describe("hasPlay", () => {
  beforeEach(() => _resetCacheForTests());

  it("returns false for null snap or viewer", () => {
    expect(hasPlay(null, "p0", ALL_RESPONSES)).toBe(false);
    expect(hasPlay(snap(), null, ALL_RESPONSES)).toBe(false);
  });

  it("returns false when viewer does not hold priority", () => {
    const s = snap({ priorityHolder: 1, moves: [pass, play("cast", "c-bolt")] });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });

  it("returns false during no-priority steps (Untap / Cleanup sentinel)", () => {
    const s = snap({ step: "untap", priorityHolder: -1, moves: [pass, play("cast", "c-bolt")] });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });

  it("is true for any non-pass, non-mana move the server enumerated", () => {
    for (const kind of ["land", "cast", "activate", "attack", "block", "choice"] as const) {
      const s = snap({ moves: [pass, play(kind)] });
      expect(hasPlay(s, "p0", ALL_RESPONSES), `kind=${kind}`).toBe(true);
    }
  });

  // #1307: an untapped land is not something to do. Before, a mana
  // move counted, so any board with a land on it held every stop.
  it("is false when the only non-pass moves are mana abilities", () => {
    const s = snap({ moves: [pass, play("mana", "c-forest"), play("mana", "c-island")] });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });

  it("is false when yielding is the only move", () => {
    expect(hasPlay(snap({ moves: [pass] }), "p0", ALL_RESPONSES)).toBe(false);
  });

  it("is false when the server enumerated nothing at all", () => {
    expect(hasPlay(snap({ moves: [] }), "p0", ALL_RESPONSES)).toBe(false);
  });

  // The affordability case the old card-walk could not see. It read
  // type lines and said "you hold an instant, therefore you have a
  // response", with no idea whether the mana was there. The
  // enumerator pays for what it offers, so an unaffordable hand is
  // now correctly a skippable window.
  it("is false for a hand it cannot pay for, which the old card walk called a response", () => {
    const s = snap({
      hand: [card("bolt", "Instant"), card("wrath", "Sorcery")],
      moves: [pass],
    });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });

  // Compatibility: no move list on a frame where the viewer holds
  // priority means a pre-S31 server, or a field we dropped. Stopping
  // costs one click; skipping costs the player a window.
  it("errs toward stopping when the server shipped no move list", () => {
    expect(hasPlay(snap(), "p0", ALL_RESPONSES)).toBe(true);
    expect(hasPlay(snap({ priorityHolder: 1 }), "p0", ALL_RESPONSES)).toBe(false);
  });
});

// #328 — the defending player's declare-blockers window. Blocking is
// a turn-based action, not a priority response, so it was invisible
// to every auto-pass gate: the player in the bug report had their one
// chance to block passed for them and took eight unblocked damage
// with an untapped creature on the table.
describe("owesBlockDecision", () => {
  beforeEach(() => _resetCacheForTests());

  // blockSnap builds a declare-blockers snapshot on the opponent's
  // turn where the viewer (p0, seat 0) holds priority — the exact
  // shape of replay seq 307 in the bug report.
  function blockSnap(seats: number[] | undefined): GameView {
    const s = snap({
      step: "declare_blockers",
      activeSeat: 1,
      priorityHolder: 0,
    });
    s.turn.block_decision_seats = seats;
    return s;
  }

  it("is true when the server says the viewer's seat owes a decision", () => {
    expect(owesBlockDecision(blockSnap([0]), "p0")).toBe(true);
  });

  it("is false when only another seat owes a decision", () => {
    expect(owesBlockDecision(blockSnap([1]), "p0")).toBe(false);
  });

  it("is false when the field is absent or empty", () => {
    expect(owesBlockDecision(blockSnap(undefined), "p0")).toBe(false);
    expect(owesBlockDecision(blockSnap([]), "p0")).toBe(false);
  });

  it("is false for a null snap, a null viewer, or an unseated viewer", () => {
    expect(owesBlockDecision(null, "p0")).toBe(false);
    expect(owesBlockDecision(blockSnap([0]), null)).toBe(false);
    expect(owesBlockDecision(blockSnap([0]), "nobody")).toBe(false);
  });

  it("does not require the viewer to hold priority", () => {
    // The active player holds priority first on entering the step.
    // The defender still owes the decision, and the guard must hold
    // when priority reaches them a moment later.
    const s = blockSnap([0]);
    s.turn.priority_holder = 1;
    expect(owesBlockDecision(s, "p0")).toBe(true);
  });
});

describe("blockDeclarationPending (#1279)", () => {
  beforeEach(() => _resetCacheForTests());

  function pendingSnap(pending: number[] | undefined, declared?: number[]): GameView {
    const s = snap({
      step: "declare_blockers",
      activeSeat: 1,
      priorityHolder: 1,
    });
    s.turn.block_pending_seats = pending;
    s.turn.blocks_declared_seats = declared;
    return s;
  }

  it("is true while the viewer's declaration is still open", () => {
    expect(blockDeclarationPending(pendingSnap([0]), "p0")).toBe(true);
  });

  it("is false once the viewer has declared, even with no blocks", () => {
    expect(blockDeclarationPending(pendingSnap(undefined, [0]), "p0")).toBe(false);
  });

  it("is false when only another seat is still declaring", () => {
    expect(blockDeclarationPending(pendingSnap([1]), "p0")).toBe(false);
  });

  it("is independent of the #328 decision list", () => {
    // A defender who has blocked with everything owes no decision but
    // still has to say they are done.
    const s = pendingSnap([0]);
    s.turn.block_decision_seats = [];
    expect(owesBlockDecision(s, "p0")).toBe(false);
    expect(blockDeclarationPending(s, "p0")).toBe(true);
  });

  it("is false for a null snap, a null viewer, or an unseated viewer", () => {
    expect(blockDeclarationPending(null, "p0")).toBe(false);
    expect(blockDeclarationPending(pendingSnap([0]), null)).toBe(false);
    expect(blockDeclarationPending(pendingSnap([0]), "nobody")).toBe(false);
  });
});

describe("hasPlay — #328 blocking window", () => {
  beforeEach(() => _resetCacheForTests());

  it("is true when the viewer owes a block decision and has nothing else to do", () => {
    // The server enumerated and found nothing but pass — every
    // priority-shaped branch says "nothing to do", which is precisely
    // how smart-skip would eat the window.
    const s = snap({
      step: "declare_blockers",
      activeSeat: 1,
      priorityHolder: 0,
      battlefield: [card("enemy", "Creature", { controller: "p1" })],
      moves: [pass],
    });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
    s.turn.block_decision_seats = [0];
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(true);
  });

  it("still passes a declare-blockers window the viewer cannot block in", () => {
    const s = snap({
      step: "declare_blockers",
      activeSeat: 1,
      priorityHolder: 0,
      battlefield: [card("enemy", "Creature", { controller: "p1" })],
      moves: [pass],
    });
    s.turn.block_decision_seats = [1];
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });

  // The two signals must not be able to disagree: a `block` move in
  // the list and `block_decision_seats` come off the same server-side
  // eligibility test (#328), and either one alone is enough to hold
  // the window open. The defender may be reading a frame where the
  // active player still holds priority, which is why the seat list
  // exists at all.
  it("holds the window on a block move even before the seat list arrives", () => {
    const s = snap({
      step: "declare_blockers",
      activeSeat: 1,
      priorityHolder: 0,
      moves: [pass, play("block", "c-my-bear")],
    });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(true);
  });
});

// #599 — the attacking half of the #328 guard. A bulk declaration
// taps every attacker it declares, so the enumerator has nothing left
// to offer and smart auto-pass would close the window the undo lives
// in.
describe("hasPlay — #599 declare-attackers review window", () => {
  beforeEach(() => _resetCacheForTests());

  const attacker = (name: string, extras = {}) =>
    card(name, "Creature — Bear", { controller: "p0", ...extras });

  it("holds the window once the viewer has declared an attacker", () => {
    const s = snap({
      step: "declare_attackers",
      activeSeat: 0,
      priorityHolder: 0,
      battlefield: [attacker("declared", { attacking_target: "p1", tapped: true })],
      moves: [pass],
    });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(true);
  });

  it("passes a declare-attackers window with nothing declared", () => {
    // Nothing swung, nothing to review: the seat with no attack move
    // left is a seat with nothing to do, which is what smart-skip is
    // for.
    const s = snap({
      step: "declare_attackers",
      activeSeat: 0,
      priorityHolder: 0,
      battlefield: [attacker("idle", { tapped: true })],
      moves: [pass],
    });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });

  it("does not hold the window for a seat that is not attacking", () => {
    // The defender sees the attack; the review window belongs to the
    // player who declared it.
    const s = snap({
      step: "declare_attackers",
      activeSeat: 1,
      priorityHolder: 0,
      battlefield: [
        card("theirs", "Creature — Bear", { controller: "p1", attacking_target: "p0" }),
      ],
      moves: [pass],
    });
    expect(hasPlay(s, "p0", ALL_RESPONSES)).toBe(false);
  });
});

describe("hasDeclaredAttackers", () => {
  it("is false outside declare_attackers, even with attackers on the board", () => {
    const s = snap({
      step: "declare_blockers",
      activeSeat: 0,
      priorityHolder: 0,
      battlefield: [card("mine", "Creature — Bear", { controller: "p0", attacking_target: "p1" })],
    });
    expect(hasDeclaredAttackers(s, "p0")).toBe(false);
  });

  it("is false for a null snapshot or viewer", () => {
    expect(hasDeclaredAttackers(null, "p0")).toBe(false);
    expect(hasDeclaredAttackers(snap({ step: "declare_attackers" }), null)).toBe(false);
  });
});

// #672: taking the last attacker out of combat must not let smart
// auto-pass close the step the correction was made in.
describe("holdCombatWindow", () => {
  beforeEach(() => _resetCacheForTests());

  it("keeps hasPlay true in the window the edit was made in, and only there", () => {
    const here = snap({
      step: "begin_combat",
      activeSeat: 0,
      priorityHolder: 0,
      moves: [pass],
    });
    expect(hasPlay(here, "p0", ALL_RESPONSES)).toBe(false);
    holdCombatWindow(here);
    expect(combatWindowHeld(here)).toBe(true);
    expect(hasPlay(here, "p0", ALL_RESPONSES)).toBe(true);
    const later = snap({
      step: "end_combat",
      activeSeat: 0,
      priorityHolder: 0,
      moves: [pass],
    });
    expect(combatWindowHeld(later)).toBe(false);
    expect(hasPlay(later, "p0", ALL_RESPONSES)).toBe(false);
  });
});

// #1571 (CR 508.1d): the attack a requirement owes holds autopass,
// read off the server's must_attack stamp and nothing else.
describe("owesAttackRequirement", () => {
  it("is true for the active viewer with a must_attack creature in declare_attackers", () => {
    const s = snap({
      step: "declare_attackers",
      activeSeat: 0,
      priorityHolder: 0,
      battlefield: [card("zurgo", "Creature — Orc", { controller: "p0", must_attack: true })],
    });
    expect(owesAttackRequirement(s, "p0")).toBe(true);
  });

  it("is false for another seat, another step, or no stamp", () => {
    const owed = card("zurgo", "Creature — Orc", { controller: "p0", must_attack: true });
    expect(
      owesAttackRequirement(
        snap({ step: "declare_attackers", activeSeat: 0, battlefield: [owed] }),
        "p1",
      ),
    ).toBe(false);
    expect(
      owesAttackRequirement(
        snap({ step: "declare_blockers", activeSeat: 0, battlefield: [owed] }),
        "p0",
      ),
    ).toBe(false);
    const plain = card("bear", "Creature — Bear", { controller: "p0" });
    expect(
      owesAttackRequirement(
        snap({ step: "declare_attackers", activeSeat: 0, battlefield: [plain] }),
        "p0",
      ),
    ).toBe(false);
    expect(owesAttackRequirement(null, "p0")).toBe(false);
  });
});

// #3490: a rebound card in exile the viewer may cast now holds autopass,
// because passing is the decline and auto-pass passed 80 ms after
// "Cast it free", before the target picker was answered.
describe("owesFreeCast", () => {
  const withExile = (cards: CardView[]): GameView => ({
    ...snap({ step: "upkeep" }),
    exile: { kind: "exile", owner: "", count: cards.length, cards },
  });
  const rebound = (extras: Partial<CardView> = {}, closes = true): CardView =>
    card("Quantum Misalignment", "Sorcery", {
      castable_here: true,
      exile_play: { player: "p0", cast_only: true, closes_on_pass: closes || undefined },
      ...extras,
    });

  it("is true for a castable exile card whose grant a pass would end", () => {
    expect(owesFreeCast(withExile([rebound()]), "p0")).toBe(true);
  });

  it("is false when the grant outlasts a pass (impulse exile)", () => {
    expect(owesFreeCast(withExile([rebound({}, false)]), "p0")).toBe(false);
  });

  // #3625: Buster Sword / Rishkar's Expertise leave the card in hand.
  describe("a free cast from hand", () => {
    const granted = (extras: Partial<CardView> = {}): CardView =>
      card("Lightning Bolt", "Instant", {
        closes_on_pass: true,
        alternative_costs: [{ key: "granted-cost", label: "Free" } as never],
        ...extras,
      });
    const withHand = (cards: CardView[]): GameView => snap({ step: "upkeep", hand: cards });

    it("is true for a hand card with a pass-closed free offer", () => {
      expect(owesFreeCast(withHand([granted()]), "p0")).toBe(true);
    });

    it("is false without the flag, without the offer, or once timing closes the offer", () => {
      expect(owesFreeCast(withHand([granted({ closes_on_pass: undefined })]), "p0")).toBe(false);
      expect(owesFreeCast(withHand([granted({ alternative_costs: [] })]), "p0")).toBe(false);
      expect(
        owesFreeCast(
          withHand([
            granted({
              alternative_costs: [{ key: "granted-cost", timing_closed: true } as never],
            }),
          ]),
          "p0",
        ),
      ).toBe(false);
      expect(owesFreeCast(withHand([granted()]), "p1")).toBe(false);
    });
  });

  it("is false when nothing can be cast now (no legal target), or it is another seat's grant", () => {
    expect(owesFreeCast(withExile([rebound({ castable_here: false })]), "p0")).toBe(false);
    expect(owesFreeCast(withExile([rebound()]), "p1")).toBe(false);
    expect(owesFreeCast(withExile([]), "p0")).toBe(false);
    expect(owesFreeCast(null, "p0")).toBe(false);
  });
});

// #628 (CR 732) — the loop breaker's client half. The autopass gate
// and the banner both read these two, so they are the only thing
// between a server that has spotted a loop and a browser that would
// otherwise keep feeding it.
describe("autopassSuspended", () => {
  it("is false on a quiet table", () => {
    expect(autopassSuspended(snap())).toBe(false);
  });

  it("is true whenever the server ships a loop notice", () => {
    const s = snap();
    s.loop_notice = { label: "Mirror Engine — create a Spark", count: 25 };
    expect(autopassSuspended(s)).toBe(true);
  });

  it("is false for a missing snapshot rather than throwing", () => {
    expect(autopassSuspended(null)).toBe(false);
    expect(autopassSuspended(undefined)).toBe(false);
  });
});

describe("loopNoticeText", () => {
  it("is empty when nothing is suspected", () => {
    expect(loopNoticeText(snap())).toBe("");
    expect(loopNoticeText(null)).toBe("");
  });

  it("reads the label straight through, since it already names card and ability", () => {
    const s = snap();
    s.loop_notice = { label: "Mirror Engine — create a Spark", count: 25 };
    expect(loopNoticeText(s)).toBe(
      "Mirror Engine — create a Spark has resolved 25 times this turn.",
    );
  });

  it("still says something useful when the ability has no label", () => {
    const s = snap();
    s.loop_notice = { label: "", count: 40 };
    expect(loopNoticeText(s)).toBe("An ability has resolved 40 times this turn.");
  });

  it("says what passing means for a mandatory loop (CR 732.4)", () => {
    const s = snap();
    s.loop_notice = { label: "Flow Engine — gain 1 life", count: 25, mandatory: true };
    expect(loopNoticeText(s)).toBe(
      "Flow Engine — gain 1 life has resolved 25 times this turn. Nothing can stop it: if everyone passes again, the game is a draw.",
    );
  });
});

// #6859: a cast under a live miracle grant, read off the move list.
describe("owesMiracleCast", () => {
  const withMoves = (moves: LegalMoveView[]): GameView => ({
    ...snap({ step: "draw" }),
    legal_moves: moves,
  });
  const cast = (alt: string | undefined, player = "p0"): LegalMoveView => ({
    type: "cast_spell",
    player,
    kind: "cast",
    label: "Cast Terminus",
    source: "c1",
    params: { instance_id: "c1", from_zone: "hand", ...(alt ? { alternative_cost: alt } : {}) },
  });

  it("is true for a miracle cast on offer", () => {
    expect(owesMiracleCast(withMoves([cast("miracle")]), "p0")).toBe(true);
    expect(owesMiracleCast(withMoves([cast("granted-miracle")]), "p0")).toBe(true);
  });

  it("is false for any other cast, another seat's move, or no move list", () => {
    expect(owesMiracleCast(withMoves([cast(undefined)]), "p0")).toBe(false);
    expect(owesMiracleCast(withMoves([cast("flashback")]), "p0")).toBe(false);
    expect(owesMiracleCast(withMoves([cast("miracle", "p1")]), "p0")).toBe(false);
    expect(owesMiracleCast(snap({ step: "draw" }), "p0")).toBe(false);
  });
});
