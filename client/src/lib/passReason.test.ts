// passReason.test.ts — #3343: why an automatic pass passed, and when the
// chip's Undo still works.

import { describe, it, expect, vi } from "vitest";

import {
  autopassDecision,
  autopassStop,
  isBluff,
  type AutopassGates,
  type AutopassStop,
} from "./autopassDecision";
import {
  BLUFF_PASS_REASON,
  HOLD_PASS_REASON,
  NO_INTERACTION_PASS_REASON,
  OWN_TRIGGER_FIRST_PASS_REASON,
  STOP_LINE_MAX,
  UNMATCHED_ANSWER_PASS_REASON,
  VALUE_INSTANT_PASS_REASON,
  autopassReason,
  autopassStopLine,
  passNoticeRequest,
  passNoticeText,
  passNoticeUndoable,
  responseCards,
  timedPassReason,
  type PassNotice,
  type PassNoticeFacts,
} from "./passReason";
import { L } from "./labels";
import type { GameView, LegalMoveView, PlayerView } from "./protocol";
import { ALL_RESPONSES, DEFAULT_RESPONSES } from "./responseWindow";
import { STEP_LABELS, type StepID } from "./turn";

// The autopassDecision.test.ts baseline: an unstopped window that passes.
function gates(overrides: Partial<AutopassGates> = {}): AutopassGates {
  return {
    viewerHasPriority: true,
    tableBusy: false,
    hasPendingChoice: false,
    owesBlockDecision: false,
    owesAttackRequirement: false,
    owesFreeCast: false,
    loopSuspended: false,
    step: "upkeep",
    autopassToggle: false,
    viewerIsActive: false,
    manualStop: false,
    passMode: "smart",
    stackEmpty: true,
    holdPriority: false,
    autoPassOwnStack: true,
    ownsEveryStackItem: false,
    stepStop: undefined,
    stepStopsOnlyWhenCanAct: true,
    hasResponse: false,
    hasPlay: false,
    engineMayMissMana: false,
    combatWindow: false,
    oppEndWindow: false,
    bluffCounter: false,
    bluffInstant: false,
    bluffManual: false,
    ...overrides,
  };
}

describe("autopassReason — worded from the branch that passed", () => {
  it("names Skip to my turn", () => {
    expect(autopassReason(gates({ autopassToggle: true }))).toBe("skipping to your turn");
  });

  it("#10109: names No interaction where it passed, and its pause where it stopped", () => {
    const g = gates({ noInteraction: true, stackEmpty: false, hasResponse: true });
    expect(autopassReason(g)).toBe(NO_INTERACTION_PASS_REASON);
    expect(autopassStopLine({ ...g, manualStop: true })).toMatch(
      new RegExp(`^${L.noInteraction} paused: `),
    );
    // The viewer's own turn with nothing of an opponent's: the usual words.
    expect(autopassReason(gates({ noInteraction: true, viewerIsActive: true }))).toBe(
      "no stop set for Upkeep",
    );
  });

  it("#9316: names End turn, and says Smart's reason for an opponent's item", () => {
    const g = gates({ endingTurn: true, autopassToggle: true });
    expect(autopassReason(g)).toBe("ending your turn");
    expect(autopassReason({ ...g, stackEmpty: false, ownsEveryStackItem: true })).toBe(
      "ending your turn",
    );
    expect(autopassReason({ ...g, stackEmpty: false })).toBe("nothing to respond with");
  });

  it("names an opponent's item with nothing to answer it", () => {
    expect(autopassReason(gates({ stackEmpty: false }))).toBe("nothing to respond with");
  });

  it("#2877: names a value instant that did not stop an opponent's item", () => {
    const g = gates({ stackEmpty: false, heldValueInstant: true });
    expect(autopassDecision(g)).toBe("pass");
    expect(autopassReason(g)).toBe(VALUE_INSTANT_PASS_REASON);
    expect(VALUE_INSTANT_PASS_REASON).toBe("only a value instant to respond with");
  });

  describe("#4734: nothing you hold answers this", () => {
    it("is the amendment's wording", () => {
      expect(UNMATCHED_ANSWER_PASS_REASON).toBe("nothing you hold answers this");
      expect(
        passNoticeText({ frame: "f", reason: UNMATCHED_ANSWER_PASS_REASON, actionsSent: 1 }),
      ).toBe("Passed for you: nothing you hold answers this");
    });

    it("names a held answer that did not stop an opponent's item", () => {
      const g = gates({ stackEmpty: false, heldUnmatchedAnswer: true });
      expect(autopassDecision(g)).toBe("pass");
      expect(autopassReason(g)).toBe(UNMATCHED_ANSWER_PASS_REASON);
    });

    it("outranks the value instant's reason: nothing held answers, Opt or not", () => {
      const g = gates({ stackEmpty: false, heldUnmatchedAnswer: true, heldValueInstant: true });
      expect(autopassReason(g)).toBe(UNMATCHED_ANSWER_PASS_REASON);
    });

    it("names it in an empty-stack key window with nothing to respond with", () => {
      for (const w of [{ combatWindow: true }, { oppEndWindow: true }]) {
        const g = gates({ step: "declare_attackers", ...w, heldUnmatchedAnswer: true });
        expect(autopassDecision(g)).toBe("pass");
        expect(autopassReason(g)).toBe(UNMATCHED_ANSWER_PASS_REASON);
        expect(autopassReason({ ...g, heldUnmatchedAnswer: false })).toBe(
          "nothing to respond with in Declare Attackers",
        );
      }
    });

    it("names it on a ticked step with nothing to do", () => {
      const g = gates({ step: "upkeep", stepStop: true, heldUnmatchedAnswer: true });
      expect(autopassDecision(g)).toBe("pass");
      expect(autopassReason(g)).toBe(UNMATCHED_ANSWER_PASS_REASON);
    });

    it("leaves a quiet step as it was: it would have passed with no verdict at all", () => {
      const g = gates({ step: "upkeep", heldUnmatchedAnswer: true });
      expect(autopassDecision(g)).toBe("pass");
      expect(autopassReason(g)).toBe("no stop set for Upkeep");
    });

    it("never replaces Skip to my turn's or the viewer's own stack's reason", () => {
      expect(autopassReason(gates({ autopassToggle: true, heldUnmatchedAnswer: true }))).toBe(
        "skipping to your turn",
      );
      expect(
        autopassReason(
          gates({ stackEmpty: false, ownsEveryStackItem: true, heldUnmatchedAnswer: true }),
        ),
      ).toBe("everything on the stack is yours");
    });

    it("rides on the stack hold's pass too", () => {
      const g = gates({ stackEmpty: false, heldUnmatchedAnswer: true });
      expect(timedPassReason("hold", "pass", g)).toBe(
        `stack hold ended, ${UNMATCHED_ANSWER_PASS_REASON}`,
      );
      expect(timedPassReason("hold", "pass", gates({ stackEmpty: false }))).toBe(HOLD_PASS_REASON);
    });
  });

  it("names a stack that is all the viewer's own", () => {
    expect(autopassReason(gates({ stackEmpty: false, ownsEveryStackItem: true }))).toBe(
      "everything on the stack is yours",
    );
  });

  it("#7859: names your own trigger on top of an opponent's item, whatever you hold", () => {
    const g = gates({ stackEmpty: false, topIsOwnTrigger: true, hasResponse: true });
    expect(autopassDecision(g)).toBe("pass");
    expect(autopassReason(g)).toBe(OWN_TRIGGER_FIRST_PASS_REASON);
    expect(autopassReason({ ...g, ownsEveryStackItem: true })).toBe(
      "everything on the stack is yours",
    );
  });

  it("names an unticked step", () => {
    expect(autopassReason(gates({ step: "upkeep" }))).toBe("no stop set for Upkeep");
  });

  it("names a ticked step with nothing to do in it", () => {
    expect(
      autopassReason(gates({ step: "declare_attackers", stepStop: true, hasPlay: false })),
    ).toBe("nothing to do in Declare Attackers");
  });

  it("names a combat or end-step window with nothing to respond with", () => {
    expect(autopassReason(gates({ step: "declare_blockers", combatWindow: true }))).toBe(
      "nothing to respond with in Declare Blockers",
    );
    expect(autopassReason(gates({ step: "end", oppEndWindow: true }))).toBe(
      "nothing to respond with in End",
    );
  });

  it("is a sentence, never empty, wherever the decision says pass", () => {
    // Walk the gates that can differ and check every pass has a reason.
    const bools = [false, true];
    let passes = 0;
    for (const autopassToggle of bools)
      for (const stackEmpty of bools)
        for (const ownsEveryStackItem of bools)
          for (const hasResponse of bools)
            for (const combatWindow of bools)
              for (const stepStop of [undefined, true, false])
                for (const passMode of ["smart", "careful", "manual"] as const) {
                  const g = gates({
                    autopassToggle,
                    stackEmpty,
                    ownsEveryStackItem,
                    hasResponse,
                    combatWindow,
                    stepStop,
                    passMode,
                  });
                  if (autopassDecision(g) !== "pass") continue;
                  passes++;
                  expect(autopassReason(g).trim(), JSON.stringify(g)).not.toBe("");
                }
    expect(passes).toBeGreaterThan(10);
  });
});

describe("autopassStopLine — why auto-pass stopped the viewer (#9320)", () => {
  const oppItem = { stackEmpty: false };
  const hand = () => ["Counterspell"];

  // One window for every gate that can stop the viewer, and the line it gets.
  // "" is a deliberate silence. The type makes a new gate add a row here.
  const cases: Record<AutopassStop, [Partial<AutopassGates>, string | null]> = {
    "no-priority": [{ viewerHasPriority: false }, null],
    "table-busy": [{ tableBusy: true }, ""],
    prompt: [{ hasPendingChoice: true }, ""],
    blocks: [{ owesBlockDecision: true }, "Stopped: you can block"],
    attacks: [{ owesAttackRequirement: true }, "Stopped: an attack to decide"],
    "free-cast": [{ owesFreeCast: true }, "Stopped: you have a free cast to use"],
    loop: [{ loopSuspended: true }, ""],
    "loop-demo": [{ loopDemo: true }, ""],
    undone: [{ undoneHere: true }, "Stopped: you used Undo"],
    "took-over": [{ undoneHere: true, tookOver: true }, "Stopped: you switched to this device"],
    picking: [{ picking: true }, ""],
    "no-step": [{ step: null }, ""],
    pin: [{ manualStop: true, step: "end" }, "Stopped: your End step pin"],
    "stack-stop": [{ ...oppItem, stackStopOnTop: true }, "Stopped: your Stop here mark"],
    off: [{ passMode: "manual" }, ""],
    miracle: [{ owesMiracleCast: true }, "Stopped: you can cast your miracle card"],
    "hold-on": [{ ...oppItem, holdPriority: true }, "Stopped: hold is on"],
    "own-stack": [
      { ...oppItem, ownsEveryStackItem: true, autoPassOwnStack: false },
      "Stopped: your own stack, by your setting",
    ],
    careful: [{ ...oppItem, passMode: "careful" }, "Stopped: Careful mode"],
    response: [{ ...oppItem, hasResponse: true }, "Stopped: you can use Counterspell"],
    matched: [{ matchedResponse: true }, "Stopped: you can use Counterspell"],
    "step-stop": [
      { stepStop: true, hasPlay: true, viewerIsActive: true },
      "Stopped: your Upkeep stop",
    ],
    bluff: [{ ...oppItem, bluffCounter: true, bluffManual: true }, ""],
  };

  it.each(Object.entries(cases))("%s", (why, [over, line]) => {
    const g = gates(over);
    expect(autopassStop(g)).toBe(why);
    expect(autopassStopLine(g, hand)).toBe(line);
  });

  it("answers exactly where the decision stops, over every pair of gates", () => {
    const flips: Partial<AutopassGates>[] = [
      ...Object.values(cases).map(([over]) => over),
      { autopassToggle: true },
      { endingTurn: true, viewerIsActive: true },
      { viewerIsActive: true },
      { hasPlay: true },
      { topIsOwnTrigger: true },
      { combatWindow: true },
      { oppEndWindow: true },
      { bluffInstant: true },
      { stepStop: true, stepStopsOnlyWhenCanAct: false },
      { step: "precombat_main", viewerIsActive: true },
    ];
    let stops = 0;
    for (const a of flips)
      for (const b of flips)
        for (const c of flips) {
          const g = gates({ ...a, ...b, ...c });
          const v = autopassDecision(g);
          const stopped = v === "hold" || (isBluff(v) && v.manual);
          expect(autopassStop(g) !== null, JSON.stringify(g)).toBe(stopped);
          expect(autopassStopLine(g) !== null, JSON.stringify(g)).toBe(
            stopped && g.viewerHasPriority,
          );
          if (stopped) stops++;
        }
    expect(stops).toBeGreaterThan(1000);
  });

  it("names the gate that decided, not another that is also set", () => {
    expect(autopassStopLine(gates({ ...oppItem, manualStop: true, hasResponse: true }), hand)).toBe(
      "Stopped: your Upkeep pin",
    );
    expect(
      autopassStopLine(gates({ ...oppItem, holdPriority: true, hasResponse: true }), hand),
    ).toBe("Stopped: hold is on");
  });

  it("says End turn or Skip to my turn paused, and for what", () => {
    const pin = { manualStop: true, step: "postcombat_main" };
    expect(autopassStopLine(gates({ ...pin, autopassToggle: true }))).toBe(
      "Skip paused: your Main 2 pin",
    );
    const ending = { viewerIsActive: true, endingTurn: true };
    expect(autopassStopLine(gates({ ...pin, ...ending, autopassToggle: true }))).toBe(
      "End turn paused: your Main 2 pin",
    );
    expect(autopassStopLine(gates({ ...oppItem, ...ending, hasResponse: true }), hand)).toBe(
      "End turn paused: you can use Counterspell",
    );
  });

  it("is quiet in the viewer's own main phase only while there is something to play", () => {
    const main = { step: "precombat_main", viewerIsActive: true, stepStop: true };
    expect(autopassStopLine(gates({ ...main, hasPlay: true }))).toBe("");
    expect(autopassStopLine(gates({ ...main, hasPlay: true, undoneHere: true }))).toBe("");
    const empty = { ...main, stepStopsOnlyWhenCanAct: false };
    expect(autopassStopLine(gates(empty))).toBe("Stopped: your Main 1 stop");
    expect(autopassStopLine(gates({ ...main, undoneHere: true }))).toBe("Stopped: you used Undo");
  });

  it("says a ticked stop on an opponent's turn is that one", () => {
    const g = gates({ step: "draw", stepStop: true, stepStopsOnlyWhenCanAct: false });
    expect(autopassStopLine(g)).toBe("Stopped: your stop on opponents' Draw step");
  });

  it("names one or two cards, and says less when they do not fit", () => {
    const line = (...cards: string[]) =>
      autopassStopLine(gates({ ...oppItem, hasResponse: true }), () => cards);
    expect(line("Counterspell", "Negate")).toBe("Stopped: you can use Counterspell or Negate");
    expect(line("Counterspell", "Negate", "Opt")).toBe("Stopped: you can respond");
    expect(line("Asmoranomardicadaistinaculdacar")).toBe("Stopped: you can respond");
    expect(line()).toBe("Stopped: you can respond");
  });

  it("fits one line at every step, whatever is paused", () => {
    for (const step of Object.keys(STEP_LABELS) as StepID[])
      for (const viewerIsActive of [true, false])
        for (const autopassToggle of [true, false])
          for (const over of [
            { manualStop: true },
            { stepStop: true, stepStopsOnlyWhenCanAct: false },
          ]) {
            const line = autopassStopLine(gates({ step, viewerIsActive, autopassToggle, ...over }));
            expect((line ?? "").length, `${line}`).toBeLessThanOrEqual(STOP_LINE_MAX);
          }
  });

  it("asks for the cards only when the line names them, matched ones for a matched stop", () => {
    const cards = vi.fn(() => ["Stifle"]);
    autopassStopLine(gates({ manualStop: true, hasResponse: true }), cards);
    expect(cards).not.toHaveBeenCalled();
    autopassStopLine(gates({ ...oppItem, hasResponse: true }), cards);
    expect(cards).toHaveBeenLastCalledWith(false);
    autopassStopLine(gates({ matchedResponse: true }), cards);
    expect(cards).toHaveBeenLastCalledWith(true);
  });
});

describe("responseCards", () => {
  const card = (id: string, name: string) => ({ instance_id: id, name });
  const move = (source: string, over: Partial<LegalMoveView> = {}): LegalMoveView =>
    ({ type: "cast_spell", player: "me", kind: "cast", label: "x", source, ...over }) as never;
  const view = (moves: LegalMoveView[]): GameView =>
    ({
      seats: [
        {
          id: "me",
          seat: 0,
          hand: {
            cards: [card("c1", "Counterspell"), card("c2", "Counterspell"), card("o", "Opt")],
          },
        },
        { id: "opp", seat: 1 },
      ],
      battlefield: { cards: [{ ...card("m", "Mind Stone"), controller: "me" }] },
      stack: { count: 1, cards: [] },
      stack_items: [{ id: "s", kind: "spell", controller: "opp" }],
      turn: { active_seat: 1, priority_holder: 0, step: "precombat_main" },
      legal_moves: moves,
    }) as never;

  it("names each card once, as the response settings count it", () => {
    const v = view([
      move("c1", { targets_stack: true }),
      move("c2", { targets_stack: true }),
      move("o", { value_only: true }),
      move("m", { kind: "activate" }),
    ]);
    expect(responseCards(v, "me", DEFAULT_RESPONSES, false)).toEqual(["Counterspell"]);
    expect(responseCards(v, "me", ALL_RESPONSES, false)).toEqual([
      "Counterspell",
      "Opt",
      "Mind Stone",
    ]);
  });

  it("names only the answers the server matched when asked to", () => {
    const v = view([move("o"), move("c1", { targets_stack: true, answers_now: true })]);
    expect(responseCards(v, "me", ALL_RESPONSES, true)).toEqual(["Counterspell"]);
  });

  it("names nothing when a response has no card in sight", () => {
    expect(responseCards(view([move("c1"), move("gone")]), "me", ALL_RESPONSES, false)).toEqual([]);
    expect(responseCards(null, "me", ALL_RESPONSES, false)).toEqual([]);
  });
});

describe("timedPassReason", () => {
  it("says the bluff timer ended for a bluff verdict, whichever timer was armed", () => {
    const g = gates({ stackEmpty: false });
    expect(timedPassReason("bluff", { kind: "bluff", manual: false }, g)).toBe(BLUFF_PASS_REASON);
    expect(timedPassReason("hold", { kind: "bluff", manual: false }, g)).toBe(BLUFF_PASS_REASON);
  });

  it("says the hold ran out for a plain pass after a stack hold", () => {
    expect(timedPassReason("hold", "pass", gates({ stackEmpty: false }))).toBe(HOLD_PASS_REASON);
  });

  it("#2877: says a value instant was all there was when the hold ran out", () => {
    expect(
      timedPassReason("hold", "pass", gates({ stackEmpty: false, heldValueInstant: true })),
    ).toBe("stack hold ended, only a value instant to respond with");
  });

  it("#9315: does not blame a stack hold for the wait after a cancelled pick", () => {
    expect(timedPassReason("hold", "pass", gates({ step: "upkeep" }))).toBe(
      autopassReason(gates({ step: "upkeep" })),
    );
    expect(
      timedPassReason("hold", "pass", gates({ stackEmpty: false, autopassToggle: true })),
    ).toBe("skipping to your turn");
  });

  it("falls back to the ordinary reason when settings moved during a bluff wait", () => {
    expect(timedPassReason("bluff", "pass", gates({ stackEmpty: false }))).toBe(
      "nothing to respond with",
    );
  });
});

const seat = (over: Partial<PlayerView> = {}): PlayerView =>
  ({ id: "me", seat: 0, undos_remaining: 3, ...over }) as unknown as PlayerView;

const notice: PassNotice = { frame: "f-1", reason: "nothing to respond with", actionsSent: 4 };

function facts(over: Partial<PassNoticeFacts> = {}): PassNoticeFacts {
  return {
    ack: { id: "f-1", seq: 10 },
    lastSeq: 10,
    actionsSent: 4,
    seat: seat(),
    undoBlocked: null,
    ...over,
  };
}

describe("passNoticeUndoable — when the existing undo would take this pass back", () => {
  it("is true once the server acked the pass and nothing has happened since", () => {
    expect(passNoticeUndoable(notice, facts())).toBe(true);
    // A later snapshot is fine as long as the undo gates still say yes.
    expect(passNoticeUndoable(notice, facts({ lastSeq: 12 }))).toBe(true);
  });

  it("is false before the pass is acknowledged", () => {
    expect(passNoticeUndoable(notice, facts({ ack: null }))).toBe(false);
    // An ack for some other frame is not ours.
    expect(passNoticeUndoable(notice, facts({ ack: { id: "f-0", seq: 9 } }))).toBe(false);
    // The ack's snapshot has not been rendered yet.
    expect(passNoticeUndoable(notice, facts({ lastSeq: 9 }))).toBe(false);
  });

  it("is false once the viewer sent anything else", () => {
    expect(passNoticeUndoable(notice, facts({ actionsSent: 5 }))).toBe(false);
  });

  it("is false when the existing undo is blocked (another seat acted, no budget, game over)", () => {
    expect(
      passNoticeUndoable(
        notice,
        facts({ undoBlocked: "the last action was not yours — you can only undo your own" }),
      ),
    ).toBe(false);
    expect(passNoticeUndoable(notice, facts({ undoBlocked: "no undos remaining this turn" }))).toBe(
      false,
    );
  });

  it("is false when an automatic answer sits on top of the pass", () => {
    expect(passNoticeUndoable(notice, facts({ seat: seat({ undo_auto_answer: 12 }) }))).toBe(false);
  });
});

describe("the chip", () => {
  it("says what happened in the issue's words", () => {
    expect(passNoticeText(notice)).toBe("Passed for you: nothing to respond with");
  });

  it("is a step-rank status named for the e2e suite, with the reason as its question", () => {
    const r = passNoticeRequest(notice, false, () => {});
    expect(r.rank).toBe("step");
    expect(r.label).toBe(L.autoPassNotice);
    expect(r.question).toBe("Passed for you: nothing to respond with");
  });

  it("carries an Undo button only while undoable, and it calls back", () => {
    expect(passNoticeRequest(notice, false, () => {}).row).toBeUndefined();
    const onUndo = vi.fn();
    const row = passNoticeRequest(notice, true, onUndo).row!;
    expect(row).toHaveLength(1);
    expect(row[0].label).toBe("Undo");
    // Named apart from the dock's "Undo (N left)", which /^Undo/ counts.
    expect(row[0].ariaLabel).toBe(L.undoAutoPass);
    expect(row[0].ariaLabel).not.toMatch(/^Undo/);
    row[0].onPress?.();
    expect(onUndo).toHaveBeenCalledOnce();
  });
});

describe("the tall-stack passes say why (#10138)", () => {
  const oppItem = { stackEmpty: false, ownsEveryStackItem: false };

  it("names Resolve all, the pile above a Stop here, and a repeated trigger", () => {
    expect(autopassReason(gates({ ...oppItem, resolvingThrough: true, resolveAll: true }))).toBe(
      "resolving the stack",
    );
    expect(autopassReason(gates({ ...oppItem, resolvingThrough: true }))).toBe(
      "resolving down to your Stop here",
    );
    expect(autopassReason(gates({ ...oppItem, repeatTrigger: true }))).toBe(
      "the same trigger again",
    );
  });

  it("says Resolve all paused where something stops it", () => {
    const g = gates({ ...oppItem, resolvingThrough: true, resolveAll: true, owesFreeCast: true });
    expect(autopassStopLine(g)).toBe("Resolve all paused: you have a free cast to use");
  });
});
