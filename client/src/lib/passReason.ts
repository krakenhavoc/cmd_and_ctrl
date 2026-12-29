// passReason.ts — say why an automatic pass passed, with a one-tap Undo
// (#3343, S72).
//
// Every pass_priority the client sends without a direct click goes
// through one helper in Game.svelte (`sendPass`), and every one of them
// carries a human reason. The reason is shown in a short-lived dock chip,
// "Passed for you: <reason>", and written into the client log line a bug
// report attaches, so neither the player nor we have to guess why a
// window went by.
//
// This module is the pure half: the wording (a mirror of the branches in
// autopassDecision.ts that end in a pass), the rule for when the chip's
// Undo still works, and the chip as a dock request. The component keeps
// the timers and the send.
//
// THE UNDO. The chip's Undo sends the existing `undo` action and spends
// the existing per-turn budget; there is no free undo here (the server
// has one for an automatic answer, `undo_auto_answer`, and none for a
// pass). It is offered only while the existing undo would take THIS pass
// back, which the client can read off four facts (passNoticeUndoable):
//
//   1. the server acknowledged the pass (an `ack` naming its frame), so
//      the pass is on the undo stack at all;
//   2. the snapshot on screen is that state or a later one;
//   3. this client has sent nothing since, so the pass is still the
//      viewer's most recent action; and
//   4. the seat's `undo_blocked` / budget say an undo is allowed now, and
//      its `undo_auto_answer` is empty (an automatic answer sitting on
//      top of the pass would be what Undo took back instead).
//
// Anything else and the chip shows the reason alone. That is
// conservative on purpose: a missing Undo costs a click on the dock's own
// Undo; a wrong one takes back something the player did not mean to.

import type { DockRequest } from "./dock";
import { L } from "./labels";
import type { AutopassGates, AutopassStop, AutopassVerdict } from "./autopassDecision";
import { autopassStop, isBluff, noInteractionCovers, repeatPasses } from "./autopassDecision";
import { findCardView } from "./commanderReturn";
import type { GameView, PlayerView } from "./protocol";
import { hasMatchedResponse, hasResponse, type ResponseCategories } from "./responseWindow";
import { stepLabel } from "./turn";

// ---- the wording ------------------------------------------------------------

/** What the chip says when the bluff timer is what passed. */
export const BLUFF_PASS_REASON = "bluff timer ended";

/** What the chip says when the stack hold ran out. */
export const HOLD_PASS_REASON = "stack hold ended, nothing to respond with";

/**
 * #2877: the stack pass's reason when the viewer held only a value
 * instant (Opt, Brainstorm), which does not stop auto-pass on an
 * opponent's spell unless they ask in Settings.
 */
export const VALUE_INSTANT_PASS_REASON = "only a value instant to respond with";

/**
 * #4734 (ADR 0009's amendment of 2026-10-30): the viewer holds a response
 * the server says answers nothing in this window, such as Ranger-Captain
 * of Eos against a spell that is not an opponent's, or Flawless Maneuver
 * in an attack on another player.
 */
export const UNMATCHED_ANSWER_PASS_REASON = "nothing you hold answers this";

/**
 * #7859: the viewer's own trigger is on top of an opponent's item. The
 * viewer may hold an answer to that item; the stop for it comes once the
 * trigger has resolved.
 */
export const OWN_TRIGGER_FIRST_PASS_REASON = "your own trigger resolves first";

/** The reason for a pass that is the second half of the player's own click. */
export const ATTACK_PASS_REASON = "attackers declared";
export const NO_BLOCKS_PASS_REASON = "no blocks declared";
/** The reason for the empty declaration the "No attacks" setting sends (#3586). */
export const NO_ATTACKS_PASS_REASON = "no attacks, by your setting";

/** The reason a direct click (Next, the key) logs. */
export const MANUAL_PASS_REASON = "you passed";

/** #10109: a pass No interaction made on an opponent's turn or item. */
export const NO_INTERACTION_PASS_REASON = "no interaction is on";

/** #10138: a pass Resolve all, or the pile above a Stop here mark, made. */
export const RESOLVE_ALL_PASS_REASON = "resolving the stack";
export const STOP_HERE_PASS_REASON = "resolving down to your Stop here";

/** #10138: a pass Smart made on the 3rd or later repeat of one trigger. */
export const REPEAT_TRIGGER_PASS_REASON = "the same trigger again";

/** #9316: End turn's passes, the press itself and the ones that follow. */
export const END_TURN_PASS_REASON = "ending your turn";

/**
 * autopassReason says why autopassDecision(g) returned "pass", in the
 * order the decision reaches each branch. Only meaningful for a verdict
 * of "pass"; for anything else it still returns a sentence, never "".
 */
export function autopassReason(g: AutopassGates): string {
  // Rule 4: End turn, then Skip to my turn, which passes everything. End
  // turn past an opponent's item is worded as Smart's pass, below.
  if (g.endingTurn && (g.stackEmpty || g.ownsEveryStackItem)) return END_TURN_PASS_REASON;
  if (g.autopassToggle && !g.endingTurn) return "skipping to your turn";
  if (noInteractionCovers(g)) return NO_INTERACTION_PASS_REASON;
  if (g.resolvingThrough && !g.stackEmpty) {
    return g.resolveAll ? RESOLVE_ALL_PASS_REASON : STOP_HERE_PASS_REASON;
  }
  if (!g.stackEmpty) {
    if (g.ownsEveryStackItem) return "everything on the stack is yours";
    if (g.topIsOwnTrigger) return OWN_TRIGGER_FIRST_PASS_REASON;
    if (repeatPasses(g)) return REPEAT_TRIGGER_PASS_REASON;
    if (g.heldUnmatchedAnswer) return UNMATCHED_ANSWER_PASS_REASON;
    return g.heldValueInstant ? VALUE_INSTANT_PASS_REASON : "nothing to respond with";
  }
  const step = stepLabel(g.step);
  const where = step ? ` in ${step}` : "";
  // A held answer is blamed only where it would have held this window
  // before the verdict: a ticked step, or a combat or end-step key window.
  // Anywhere else the pass is the quiet step it always was.
  if (g.stepStop === true) {
    return g.heldUnmatchedAnswer ? UNMATCHED_ANSWER_PASS_REASON : `nothing to do${where}`;
  }
  if ((g.combatWindow || g.oppEndWindow) && !g.hasResponse) {
    return g.heldUnmatchedAnswer ? UNMATCHED_ANSWER_PASS_REASON : `nothing to respond with${where}`;
  }
  return step ? `no stop set for ${step}` : "no stop set here";
}

/**
 * timedPassReason says why a pass that waited (a timed bluff or a stack
 * hold) fired: `kind` is the timer that was armed, `verdict` what the
 * decision says now. A bluff verdict is a bluff timer ending whichever
 * timer was armed; a plain pass after a hold is the hold running out;
 * a plain pass after a bluff timer means the settings moved while it
 * waited, so the ordinary reason applies. So it does where nothing holds
 * the stack and the wait was for a cancelled pick (#9315).
 */
export function timedPassReason(
  kind: "bluff" | "hold",
  verdict: AutopassVerdict,
  g: AutopassGates,
): string {
  if (isBluff(verdict)) return BLUFF_PASS_REASON;
  if (
    kind === "hold" &&
    !g.stackEmpty &&
    !g.ownsEveryStackItem &&
    (!g.autopassToggle || g.endingTurn) &&
    !noInteractionCovers(g) &&
    !g.resolvingThrough &&
    !repeatPasses(g)
  ) {
    if (g.heldUnmatchedAnswer) return `stack hold ended, ${UNMATCHED_ANSWER_PASS_REASON}`;
    return g.heldValueInstant ? `stack hold ended, ${VALUE_INSTANT_PASS_REASON}` : HOLD_PASS_REASON;
  }
  return autopassReason(g);
}

// ---- why it stopped (#9320) ---------------------------------------------------

/**
 * The longest stop line. The narrowest dock (300px) fits about this much on
 * one line, and a second line would make the dock jump. A reason too long
 * for it falls back to its shorter wording.
 */
export const STOP_LINE_MAX = 44;

/** The line while an answer is held and its cards do not fit. */
const CAN_RESPOND_REASON = "you can respond";

/** What a stop says: wordings from fullest to shortest, or why it says nothing. */
type StopWords = readonly [string, ...string[]] | { silent: string };

/**
 * stopWords words each gate that can stop the viewer. `silent` is the reason
 * there is no line, for a stop the screen already explains or one that would
 * be noise.
 */
function stopWords(why: AutopassStop, g: AutopassGates, cards: readonly string[]): StopWords {
  const step = stepLabel(g.step);
  // "End" and "Draw" alone read as verbs.
  const at = g.step === "end" || g.step === "draw" ? `${step} step` : step;
  // The viewer's own main phase with something to play is why they are here,
  // not something that interrupted them.
  const ownPlays =
    g.viewerIsActive &&
    g.stackEmpty &&
    g.hasPlay &&
    (g.step === "precombat_main" || g.step === "postcombat_main");
  switch (why) {
    case "no-priority":
      return { silent: "nothing waits on the viewer" };
    case "table-busy":
      return { silent: "opening hands, a finished game or another player in the seat" };
    case "prompt":
      return { silent: "the prompt is on screen, or the status line names who is answering" };
    case "picking":
      return { silent: "the player opened the pick" };
    case "loop":
    case "loop-demo":
      return { silent: "the status line is about the loop" };
    case "bluff":
      return { silent: 'the status line says "bluffing"' };
    case "no-step":
      return { silent: "there is no step to name" };
    case "off":
      return { silent: "Off stops at every window, so a line would never leave" };
    case "blocks":
      return ["you can block"];
    case "attacks":
      return ["an attack to decide"];
    case "free-cast":
      return ["you have a free cast to use"];
    case "miracle":
      return ["you can cast your miracle card"];
    case "undone":
      return ownPlays ? { silent: "their own main phase, with plays to make" } : ["you used Undo"];
    case "took-over":
      return ownPlays
        ? { silent: "their own main phase, with plays to make" }
        : ["you switched to this device"];
    case "pin":
      return [`your ${at} pin`];
    case "stack-stop":
      return ["your Stop here mark"];
    case "hold-on":
      return ["hold is on"];
    case "own-stack":
      return ["your own stack, by your setting"];
    case "careful":
      return ["Careful mode"];
    case "response":
    case "matched":
      return cards.length === 1 || cards.length === 2
        ? [`you can use ${cards.join(" or ")}`, CAN_RESPOND_REASON]
        : [CAN_RESPOND_REASON];
    case "step-stop":
      if (ownPlays) return { silent: "their own main phase, with plays to make" };
      return g.viewerIsActive
        ? [`your ${at} stop`]
        : [`your stop on opponents' ${at}`, `your ${at} stop`];
  }
}

/**
 * autopassStopLine says why auto-pass stopped the viewer, from the gate the
 * decision itself stopped at. Null when it did not stop, or when the viewer
 * does not hold priority. "" is a stop with deliberately nothing to say: the
 * line about the last pass still goes.
 *
 * `cards` names what the viewer could respond with (responseCards). It is
 * asked for only when the line would use it. The line is drawn in the
 * viewer's own dock and is not sent or logged.
 */
export function autopassStopLine(
  g: AutopassGates,
  cards: (matchedOnly: boolean) => readonly string[] = () => [],
): string | null {
  const why = autopassStop(g);
  if (why === null || why === "no-priority") return null;
  const names = why === "response" || why === "matched" ? cards(why === "matched") : [];
  const words = stopWords(why, g, names);
  if ("silent" in words) return "";
  // The passes the player asked for go on once this is dealt with. End turn
  // decides first when both are on.
  const lead = g.endingTurn
    ? "End turn paused"
    : g.autopassToggle
      ? "Skip paused"
      : noInteractionCovers(g)
        ? `${L.noInteraction} paused`
        : g.resolveAll
          ? `${L.resolveAll} paused`
          : "Stopped";
  const lines = words.map((w) => `${lead}: ${w}`);
  return lines.find((l) => l.length <= STOP_LINE_MAX) ?? lines[lines.length - 1]!;
}

/**
 * responseCards names the cards the viewer could respond with, each once, as
 * the gates count a response: hasResponse, asked of one move at a time. It
 * stops at three, which is already more than the line names. Empty when a
 * response has no card the viewer can see.
 */
export function responseCards(
  view: GameView | null | undefined,
  me: string | null,
  cats: ResponseCategories,
  matchedOnly: boolean,
): string[] {
  const names: string[] = [];
  const counts = matchedOnly ? hasMatchedResponse : hasResponse;
  for (const m of view?.legal_moves ?? []) {
    const name = findCardView(view!, m.source)?.name;
    if (name && names.includes(name)) continue;
    if (!counts({ ...view!, legal_moves: [m] }, me, cats)) continue;
    if (!name) return [];
    names.push(name);
    if (names.length > 2) break;
  }
  return names;
}

// ---- the notice -------------------------------------------------------------

/** How long the chip stays, unless another request takes the dock. */
export const PASS_NOTICE_MS = 6000;

/** What the chip is about: one automatic pass this client sent. */
export interface PassNotice {
  // The pass_priority frame's id (sendAction's return), the key the
  // server's ack and any error frame name it by.
  frame: string;
  // "nothing to respond with".
  reason: string;
  // client.actionsSent right after the pass left the socket. Any later
  // action by the viewer makes it differ.
  actionsSent: number;
}

/** The live facts passNoticeUndoable reads. */
export interface PassNoticeFacts {
  // The newest ack the server sent, or null.
  ack: { id: string; seq: number } | null;
  // The seq of the snapshot on screen.
  lastSeq: number;
  // client.actionsSent now.
  actionsSent: number;
  // The viewer's own seat in the snapshot on screen.
  seat: PlayerView | null | undefined;
  // undoBlockedReason(seat, isAdmin): null when the dock's Undo is
  // enabled, the reason phrase when it is not.
  undoBlocked: string | null;
}

/**
 * passNoticeUndoable is true while the chip's Undo would take this pass
 * back. See the file comment for the four conditions.
 */
export function passNoticeUndoable(n: PassNotice, f: PassNoticeFacts): boolean {
  if (!f.ack || f.ack.id !== n.frame) return false;
  if (f.lastSeq < f.ack.seq) return false;
  if (f.actionsSent !== n.actionsSent) return false;
  if ((f.seat?.undo_auto_answer ?? 0) !== 0) return false;
  return f.undoBlocked === null;
}

/**
 * passNoticeSpoken: whether a screen reader is told of the pass. Auto-pass
 * runs at almost every step, so only a pass made while the viewer held a
 * card they could have cast is read out; the chip shows them all.
 */
export function passNoticeSpoken(n: PassNotice): boolean {
  return (
    n.reason.includes(VALUE_INSTANT_PASS_REASON) || n.reason.includes(UNMATCHED_ANSWER_PASS_REASON)
  );
}

/** The chip's sentence. */
export function passNoticeText(n: PassNotice): string {
  return `Passed for you: ${n.reason}`;
}

/**
 * passNoticeRequest is the chip as a dock request: a status, not a
 * question (the autoAnswerNoticeRequest shape). It is a `step` request,
 * so it takes no keys, blocks nothing and leaves `next` where it is; any
 * other request outranks it. Undo is a row button only while `undoable`;
 * otherwise the chip is the reason alone.
 */
export function passNoticeRequest(
  n: PassNotice,
  undoable: boolean,
  onUndo: () => void,
): DockRequest {
  return {
    rank: "step",
    label: L.autoPassNotice,
    tag: "auto-pass",
    tone: "plain",
    question: passNoticeText(n),
    live: passNoticeSpoken(n),
    row: undoable
      ? [
          {
            id: "auto-pass-undo",
            label: "Undo",
            // Not "Undo…": the dock's own Undo ("Undo (3 left)") is the
            // one the e2e suite counts with /^Undo/.
            ariaLabel: L.undoAutoPass,
            title: "Take this pass back (uses one of your undos)",
            onPress: onUndo,
          },
        ]
      : undefined,
  };
}

/**
 * stopNoticeRequest is the stop line as a dock request, in the pass chip's
 * place and under its name. It has no Undo: nothing was done. `live` is true
 * only until the line has been on screen once (AutoPassNotice.svelte).
 */
export function stopNoticeRequest(text: string, live: boolean): DockRequest {
  return { rank: "step", label: L.autoPassNotice, question: text, live };
}
