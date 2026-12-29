// The auto-pass gate chain, lifted out of Game.svelte's $effect so
// it can be tested (#526).
//
// Every rule that decides whether the client passes priority on the
// viewer's behalf used to live inline in one ~90-line `$effect`.
// That is how #526 shipped: the manual one-time stop (priorityStops
// .ts) was checked *inside* the `if (!autopass)` branch, so a pin
// was only ever consulted while the autopass toggle was off — which
// is backwards, because a pin is the one thing a player clicks
// specifically to interrupt automatic passing. A player with
// autopass on who pinned a step watched the game run straight
// through it.
//
// The component still owns the side effects (sending pass_priority,
// clearing the toggle) and the reactive reads; this module owns the
// precedence, as data in and a verdict out.
//
// PRECEDENCE, strongest first. See ADR 0009 §5, §6, the #1307
// amendment, and ADR 0143 §2.5, which replaces rules 5-7.
//
//  1. Table- and viewer-level blocks that are not questions about
//     what the viewer *may* do: no priority, mulligans open, game
//     over, eliminated, an open pending choice, an owed
//     declare-blockers decision (#328), an owed attack requirement
//     (#1571), an owed free cast (#3490), the CR 732 loop breaker (#628),
//     the viewer's own loop demonstration (ADR 0193, #4736), a pick the
//     viewer has open (#9315). None of these can be out-voted by any toggle.
//  1b. A mandatory loop the server is running to its end (ADR 0253) →
//     pass, unless the hold toggle is on or a stop is pinned.
//  2. The safety belt (ADR 0009 §7, always on since ADR 0143 §4.2): entering the viewer's
//     own precombat_main clears Skip to my turn instead of passing,
//     unless they pressed it in that main phase (#9321): then it runs to
//     their next turn's.
//  3. A manual one-time stop on this step → hold (#526). Beats the
//     autopass toggle, the stops grid, and the pass mode.
//  3b. Stop here (#10138, ADR 0009's 2026-12-29 amendment): a stack item
//     the viewer marked is on top → hold, before it resolves. Like the
//     pin it beats every pass below, Skip to my turn, No interaction and
//     Resolve all included; the mark goes when the item leaves the stack.
//  4. Skip to my turn (the session toggle) → pass. Every priority
//     window, answer in hand or not, and no bluffs (#3316). Only rule
//     1's choices and rule 3's pin stop it. End turn (#9316), while it
//     runs on the viewer's own turn, comes before it and is Smart's
//     passing whatever the pass mode: an empty stack or one that is all
//     the viewer's passes, ticked steps included, unless hold is on; an
//     opponent's item goes to rule 6, read as Smart reads it.
//  4b. No interaction (#10109, ADR 0143 §4.2's 2026-12-29 amendment),
//     the dock toggle that stays on until it is pressed again → pass
//     every window on an opponent's turn, and on the viewer's own turn
//     every stack with an opponent's item on it, whatever the viewer
//     holds and whatever the pass mode: no response, matched answer,
//     key window, ticked step or bluff stops it. Rule 1's choices and
//     rule 3's pin still do, as for Skip to my turn, and so do two
//     narrower instructions: the hold toggle on a non-empty stack, and
//     a revealed miracle's cast (#6859). The viewer's own turn with
//     nothing of an opponent's on the stack falls through to the rules
//     below, so they can still cast and attack.
//  4c. Resolve all, and a Stop here mark below the top (#10138, ADR 0143
//     §4.2's second 2026-12-29 amendment) → pass every window while the
//     stack is not empty, whatever the pass mode and whatever the viewer
//     holds. It covers the pile it was pressed on and whatever triggers as
//     that resolves; an opponent's new spell or activated ability is not
//     part of it, and the caller drops this gate while one is on the stack
//     (stackRun.ts opponentActedSince) and turns Resolve all off. Rule 1's
//     choices, the pins (3, 3b), the hold toggle and a revealed miracle
//     still stop it. An empty stack falls through: the run is over.
//  5. passMode "manual" → hold (ADR 0143 §2.1).
//  6. A non-empty stack: hold-priority armed → hold; entirely the
//     viewer's own → the #323 carve-out, which passes unless the top
//     item is the viewer's own trigger and a matched answer holds
//     (#6523), and which Smart also applies with the viewer's own
//     trigger on top of an opponent's item (#7859); passMode "careful"
//     → hold; a response → hold; a bluff if armed (Smart only); else pass
//     (#1307). In Smart, before the response check, the 3rd and later
//     repeat of one trigger in one resolution chain passes (#10138,
//     stackRun.ts repeatOnTop), unless it targets the viewer or their
//     permanent while they hold a response.
//  7. Empty stack, a combat or opponent's-end-step key window: a
//     response → hold; an instant bluff (Smart only) → bluff; else
//     fall through. ADR 0143 §2.2: this runs in Smart and Careful
//     alike, with no switch, so no setting can cost the viewer a
//     window they can respond in. Then, in any other window (an
//     opponent's upkeep, the first-strike damage step), a move the
//     server marked `answers_now: true` in an enabled category →
//     hold (ADR 0009's amendment of 2026-10-30, #4734). That clause
//     reads only a matched answer, so a move with no verdict, which
//     rule 7 leaves to the key windows, never holds here; and nothing
//     bluffs at it.
//  8. The active player's column ticks this step (ADR 0143 §2.3:
//     stepStops on the viewer's turn, stepStopsOpponents otherwise;
//     stepStopFor) → hold, unless "only when I can act"
//     (#2871, stepStopsOnlyWhenCanAct) says there is nothing to play
//     (#599 keeps the declare-attackers review window open through
//     this rule, via hasPlay). On the
//     viewer's own main phase, a spell left out for mana alone while
//     a manual mana source is out counts as something to play (ADR
//     0118 owner decision 8, engineMayMissMana).
//  9. Otherwise → pass.
//
// What counts as "a response" in rules 6 to 8 reads the server's
// `answers_now` first (responseWindow.ts, #4734): an answer that cannot
// answer what is happening is neither a response nor a play outside the
// viewer's own sorcery window, so rule 6 passes it (after the stack
// hold) and rule 8 does not tick a step for it.
//
// Bluffing is Smart's alone (ADR 0143 §4.3). Careful stops at every
// opponent item anyway, Manual stops everywhere, and the dock's bluff
// chip is disabled in both, so the decision never bluffs there either.
//
// Rule 3 sits *below* rule 2 deliberately, and it costs nothing:
// "clear-toggle" holds the cursor too, so a pinned own-precombat_main
// still stops — it just also disarms the forgotten toggle, which is
// the whole point of the belt. Putting the pin first would let a pin
// on your own main phase keep autopass armed for the rest of the
// turn.

import type { PassMode } from "./settings";
import { stopKeyFor, type StepID } from "./turn";

/**
 * stepStopFor reads rule 8's tick for this step from the column for
 * whoever is active (ADR 0143 §2.3): the My-turn column (stepStops)
 * on the viewer's own turn, the Opponents'-turns column on everyone
 * else's. The two combat damage steps share one stop (turn.ts
 * stopKeyFor). Undefined when there is no step or the map omits it.
 */
export function stepStopFor(
  columns: {
    stepStops: Record<string, boolean>;
    stepStopsOpponents: Record<string, boolean>;
  },
  step: string | null | undefined,
  viewerIsActive: boolean,
): boolean | undefined {
  if (!step) return undefined;
  const column = viewerIsActive ? columns.stepStops : columns.stepStopsOpponents;
  return column[stopKeyFor(step as StepID)];
}

// AutopassGates is the fully-resolved state the decision reads. All
// fields are plain data so the caller does the reactive reads and
// this module stays pure.
export interface AutopassGates {
  // The viewer holds priority right now.
  viewerHasPriority: boolean;
  // Mulligans open, game over, the viewer is eliminated, or a bot is
  // playing their seat (ADR 0177).
  tableBusy: boolean;
  // The viewer has an unanswered pending_choice.
  hasPendingChoice: boolean;
  // #328: the viewer owes a declare-blockers decision they can act on.
  owesBlockDecision: boolean;
  // #1571: the viewer owes an attack a CR 508.1d requirement asks for
  // (a creature stamped must_attack); the server refuses their pass.
  owesAttackRequirement: boolean;
  // #3490: the viewer holds a free cast their next pass would throw
  // away (rebound, suspend, discover, cascade); see priority.ts.
  owesFreeCast: boolean;
  // #6859: the viewer may cast a revealed miracle card for its miracle
  // cost, and their next pass ends that grant (priority.ts
  // owesMiracleCast). Holds Smart and Careful, not Skip to my turn.
  // Absent is false.
  owesMiracleCast?: boolean;
  // #628 / CR 732: the server suspended automatic passing table-wide.
  loopSuspended: boolean;
  // ADR 0193's 2026-10-30 amendment (#4736): the viewer's own loop
  // recording is armed, being recorded or ready to propose. They play
  // the iteration by hand (ADR 0193 §1), an armed one begins at the
  // priority it is waiting for, and a ready one needs that priority to
  // propose (CR 732.2a), so nothing passes it away for them. Absent is
  // false.
  loopDemo?: boolean;
  // ADR 0253 (#10139): the server is running a mandatory loop that ends
  // (GameView.loop_cycle.outcome "runs"). Nobody has a choice in it, so
  // the viewer passes through it whatever their pass mode, unless the
  // hold toggle is on or a stop is pinned on the step. Absent is false.
  loopRunning?: boolean;
  // #8909: the viewer's last action was an undo, and it gave them this
  // priority back. Passing it again would spend their undo for nothing.
  // Absent is false.
  undoneHere?: boolean;
  // #9317: undoneHere stands because the player took over from another tab
  // or device, not because of an Undo. Only the wording differs.
  tookOver?: boolean;
  // #9315: the viewer is choosing targets, X, a mode or a cost for a move
  // they have not sent (pickOpen.ts), or has attackers staged. Passing
  // would take the window the move is for. Absent is false.
  picking?: boolean;
  // The snapshot's current step, or null/undefined if unknown.
  step: string | null | undefined;
  // The session autopass toggle.
  autopassToggle: boolean;
  // #9321: the toggle was pressed in this very precombat main, the
  // viewer's own, so rule 2 leaves it on. Absent is false.
  skipPressedHere?: boolean;
  // #9316: End turn is running for the viewer, on their own turn. Absent
  // is false.
  endingTurn?: boolean;
  // #10109: the dock's No interaction toggle is on (rule 4b). Absent is
  // false.
  noInteraction?: boolean;
  // #10138: a stack item the viewer marked Stop here is on top (rule 3b).
  // Absent is false.
  stackStopOnTop?: boolean;
  // #10138: Resolve all is on, or a Stop here mark stands below the top,
  // and no opponent has cast or activated anything since (rule 4c).
  // Absent is false.
  resolvingThrough?: boolean;
  // #10138: of resolvingThrough, Resolve all is the one on (the rest is a
  // Stop here mark). Only passReason.ts reads it. Absent is false.
  resolveAll?: boolean;
  // #10138: the top item is the 3rd or later repeat of one trigger in this
  // resolution chain, with no new card joined (stackRun.ts repeatOnTop).
  // Absent is false.
  repeatTrigger?: boolean;
  // #10138: the top item targets the viewer or a permanent they control
  // (stackRun.ts topTargetsViewer). With hasResponse it keeps the stop a
  // repeated trigger would otherwise pass. Absent is false.
  topTargetsViewer?: boolean;
  // The viewer is the active player.
  viewerIsActive: boolean;
  // A manual one-time stop is pinned on `step`.
  manualStop: boolean;
  // gameplay.passMode (ADR 0143 §2.1): Smart, Careful or Manual.
  passMode: PassMode;
  // The stack is empty.
  stackEmpty: boolean;
  // The session hold-priority toggle (#323's escape hatch).
  holdPriority: boolean;
  // gameplay.autoPassOwnStack.
  autoPassOwnStack: boolean;
  // Every item on the stack belongs to the viewer (#323).
  ownsEveryStackItem: boolean;
  // #6523: the top item of the stack is a triggered ability the viewer
  // controls (holdPriority.ts topIsOwnTrigger). With matchedResponse it
  // holds the #323 carve-out: Strionic Resonator can copy the trigger.
  // #7859: in Smart it is also what puts a stack with an opponent's item
  // below under that carve-out. Absent is false.
  topIsOwnTrigger?: boolean;
  // The active player's column at this step (stepStopFor): stepStops
  // on the viewer's own turn, stepStopsOpponents on anyone else's.
  // Undefined for steps the map omits.
  stepStop: boolean | undefined;
  // gameplay.stepStopsOnlyWhenCanAct (#2871): a ticked step stops only
  // when hasPlay or engineMayMissMana says there is something to do.
  stepStopsOnlyWhenCanAct: boolean;
  // hasResponse(view, viewerID, categories) — the viewer could answer
  // (responseWindow.ts). Mana and land never count.
  hasResponse: boolean;
  // hasPlay(view, viewerID, categories) — a ticked step has something
  // in it. Carries the #328 and #599 windows.
  hasPlay: boolean;
  // #2877: with an opponent's item on the stack, the viewer holds a
  // value instant (Opt, Brainstorm) that hasResponse left out because
  // gameplay.respondValueInstants is off. The decision never reads it;
  // it is only what passReason.ts says about the pass ("only a value
  // instant to respond with"), so the player knows why Opt did not
  // stop them. Absent is false.
  heldValueInstant?: boolean;
  // hasMatchedResponse(view, viewerID, categories) — the viewer holds a
  // move the server marked `answers_now: true` in an enabled category
  // (responseWindow.ts, #4734). Rule 7's new clause reads it: in an
  // empty-stack window that is neither a combat nor an opponent's-end-step
  // key window, a matched answer holds. Rule 6 reads it too, on a stack
  // of the viewer's own whose top is their trigger (#6523). Absent is
  // false.
  matchedResponse?: boolean;
  // #4734: the viewer holds a move that would have counted as a response
  // but the server says answers nothing in this window, and nothing else
  // holds it (`!hasResponse && hasUnmatchedAnswer`). The decision never
  // reads it; it is only what passReason.ts says about the pass,
  // "nothing you hold answers this", so the player knows why their
  // Ranger-Captain or Flawless Maneuver did not stop them. Absent is
  // false.
  heldUnmatchedAnswer?: boolean;
  // engineMayMissMana(view, viewerID) — the viewer's own main phase,
  // a spell in hand the move list leaves out for mana alone, and a
  // manual mana source on the battlefield (ADR 0118 owner decision 8,
  // engineMayMissMana.ts). Holds rule 8 under only-when-can-act.
  engineMayMissMana: boolean;
  // keyWindow().combat / .oppEnd. The stack key window is derived
  // here from stackEmpty and ownsEveryStackItem.
  combatWindow: boolean;
  oppEndWindow: boolean;
  // Bluffing, each already ANDed with the session arm: represent a
  // counter (opponent stack items only), represent an instant (every
  // key window). bluffManual picks the verdict's flavour.
  bluffCounter: boolean;
  bluffInstant: boolean;
  bluffManual: boolean;
}

export interface BluffVerdict {
  kind: "bluff";
  manual: boolean;
}

// AutopassVerdict is what the component should do:
//   "hold"         — leave the cursor with the player, send nothing.
//   "pass"         — send pass_priority (subject to the caller's
//                    per-seq dedupe).
//   "clear-toggle" — disarm the autopass toggle and hold.
//   bluff          — nothing to answer with, but look as if there
//                    were: hold for a while then pass (timed), or
//                    hold until the player clicks (manual).
export type AutopassVerdict = "hold" | "pass" | "clear-toggle" | BluffVerdict;

export function isBluff(v: AutopassVerdict): v is BluffVerdict {
  return typeof v === "object" && v.kind === "bluff";
}

/**
 * AutopassStop names the gate that said "hold" (#9320). Every hold in the
 * chain below names one, and passReason.ts must word each or say why it is
 * silent, or it does not compile.
 */
export type AutopassStop =
  | "no-priority"
  | "table-busy"
  | "prompt"
  | "blocks"
  | "attacks"
  | "free-cast"
  | "loop"
  | "loop-demo"
  | "undone"
  | "took-over"
  | "picking"
  | "no-step"
  | "pin"
  // #10138: a Stop here mark on the top item.
  | "stack-stop"
  | "off"
  | "miracle"
  | "hold-on"
  | "own-stack"
  | "careful"
  // A response in a key window or on an opponent's item.
  | "response"
  // An answer the server says fits this window (#4734, #6523).
  | "matched"
  | "step-stop"
  // Not a "hold" but as much a stop: a bluff that waits for a click.
  | "bluff";

interface Stop {
  kind: "stop";
  why: AutopassStop;
}

function stop(why: AutopassStop): Stop {
  return { kind: "stop", why };
}

export function autopassDecision(g: AutopassGates): AutopassVerdict {
  const d = decide(g);
  return typeof d === "object" && d.kind === "stop" ? "hold" : d;
}

/**
 * autopassStop is the gate that stopped the viewer, or null when nothing
 * did. It is the decision's own walk, so the two cannot disagree.
 * "clear-toggle" is null: the toggle goes off, and the next decision on
 * the same frame says what stops.
 */
export function autopassStop(g: AutopassGates): AutopassStop | null {
  const d = decide(g);
  if (typeof d !== "object") return null;
  if (d.kind === "stop") return d.why;
  return d.manual ? "bluff" : null;
}

/**
 * noInteractionCovers says whether rule 4b (#10109) speaks for this
 * window: No interaction is on, and it is an opponent's turn or the
 * stack holds something that is not the viewer's own. On the viewer's
 * own turn otherwise the rules below it decide, as with the toggle off.
 */
export function noInteractionCovers(
  g: Pick<AutopassGates, "noInteraction" | "viewerIsActive" | "stackEmpty" | "ownsEveryStackItem">,
): boolean {
  if (!g.noInteraction) return false;
  return !g.viewerIsActive || (!g.stackEmpty && !g.ownsEveryStackItem);
}

/**
 * repeatPasses is rule 6's #10138 clause on its own: Smart, a repeated
 * trigger on top, and no response to something aimed at the viewer.
 */
export function repeatPasses(
  g: Pick<
    AutopassGates,
    "passMode" | "repeatTrigger" | "topTargetsViewer" | "hasResponse" | "stackEmpty"
  >,
): boolean {
  return (
    g.passMode === "smart" &&
    !g.stackEmpty &&
    !!g.repeatTrigger &&
    !(g.topTargetsViewer && g.hasResponse)
  );
}

/**
 * passesWithoutWait says whether this window's pass skips ADR 0119 §2's
 * stack hold: Skip to my turn, No interaction, Resolve all and a repeated
 * trigger were each pressed or chosen to get through the stack fast. The
 * caller reads it only once the verdict is "pass".
 */
export function passesWithoutWait(g: AutopassGates): boolean {
  if (g.autopassToggle && !g.endingTurn) return true;
  if (noInteractionCovers(g)) return true;
  if (g.resolvingThrough && !g.stackEmpty) return true;
  return !g.ownsEveryStackItem && repeatPasses(g);
}

function decide(g: AutopassGates): Exclude<AutopassVerdict, "hold"> | Stop {
  // 1. Blocks nothing can out-vote.
  if (!g.viewerHasPriority) return stop("no-priority");
  if (g.tableBusy) return stop("table-busy");
  if (g.hasPendingChoice) return stop("prompt");
  if (g.owesBlockDecision) return stop("blocks");
  if (g.owesAttackRequirement) return stop("attacks");
  if (g.owesFreeCast) return stop("free-cast");
  if (g.loopSuspended) return stop("loop");
  if (g.loopDemo) return stop("loop-demo");
  if (g.undoneHere) return stop(g.tookOver ? "took-over" : "undone");
  if (g.picking) return stop("picking");
  if (!g.step) return stop("no-step");

  // 1b. ADR 0253 (#10139): a mandatory loop the server saw will end. It
  // runs through, everyone passing, without stops; the hold toggle and
  // a pinned stop are the two ways a player keeps the cursor anyway.
  if (g.loopRunning) {
    if (g.manualStop) return stop("pin");
    if (g.holdPriority) return stop("hold-on");
    return "pass";
  }

  // 2. The safety belt (ADR 0009 §7), built in since ADR 0143 §4.2:
  // Skip to my turn ends at the viewer's own precombat main. There is no
  // setting that keeps it on. Pressed there (#9321), it ends at the next
  // turn's.
  if (g.autopassToggle && !g.skipPressedHere && g.step === "precombat_main" && g.viewerIsActive) {
    return "clear-toggle";
  }

  // 3. #526: a manual one-time stop is the player asking, this
  // cycle, for the cursor. It outranks the autopass toggle below as
  // well as the stops grid and the pass mode further down — a pin is
  // a later, narrower instruction than either. The pin is consumed
  // on the next step transition, so autopass resumes on its own
  // immediately afterwards without another click.
  if (g.manualStop) return stop("pin");

  // 3b. #10138: Stop here. The viewer marked this item to look at it
  // before it resolves, a later and narrower instruction than any toggle.
  if (!g.stackEmpty && g.stackStopOnTop) return stop("stack-stop");

  const bluff: BluffVerdict = { kind: "bluff", manual: g.bluffManual };
  // ADR 0143 §4.3: only Smart bluffs, under the toggle as well. The
  // bluff chip is disabled in Careful and Manual, and a bluff left armed
  // from an earlier game must not slip through it.
  const smart = g.passMode === "smart";

  // 4. Skip to my turn (ADR 0143 §4.2; the session toggle that was
  // "autopass"): "pass for me until my turn", and it means it (#3316).
  // It passes every priority window — an opponent's spell the viewer
  // could answer, combat, an opponent's end step, ticked steps, the
  // viewer's own stack — and never bluffs. What stops it is a decision
  // only the viewer can make: rule 1's open choice, owed block or owed
  // attack, and rule 3's pin. Until #3316 it held wherever the viewer
  // had a response, so a player holding any instant or activated
  // ability stopped at nearly every opponent spell.
  //
  // End turn (#9316) is the narrower of the two while it runs, so it
  // decides first when both are on.
  if (g.autopassToggle && !g.endingTurn) return "pass";

  // 4b. No interaction (#10109): Ian asked to "just say, hey, ignore any
  // of it" and to turn that on and off quickly. Unlike Skip to my turn it
  // does not end at the viewer's turn, and it leaves that turn alone:
  // only what opponents do is passed through. It sits above the pass
  // mode, so Manual and Careful pass there too, and above every held
  // answer. The hold toggle is a later, narrower press, so it still
  // holds a stack; a revealed miracle is the viewer's own card asking.
  if (noInteractionCovers(g)) {
    if (!g.stackEmpty && g.holdPriority) return stop("hold-on");
    if (g.owesMiracleCast) return stop("miracle");
    return "pass";
  }

  // 4c. #10138: Resolve all, or the pile above a Stop here mark. Ian asked
  // for "a resolve all" when "there are a ton of triggers on the stack and
  // I have to keep passing". The hold toggle is a later press, so it holds;
  // a revealed miracle is the viewer's own card asking.
  if (g.resolvingThrough && !g.stackEmpty) {
    if (g.holdPriority) return stop("hold-on");
    if (g.owesMiracleCast) return stop("miracle");
    return "pass";
  }

  // 5. Manual: every priority window waits for a click, except the ones
  // End turn was pressed to pass.
  if (g.passMode === "manual" && !g.endingTurn) return stop("off");

  // #6859: a revealed miracle the viewer may cast now. The reveal was the
  // viewer asking for the cast, and passing ends the grant, so neither
  // the #323 carve-out nor an unticked draw step passes it away.
  if (g.owesMiracleCast) return stop("miracle");

  // 4, End turn (#9316, ADR 0143 §2.5): with nothing of an opponent's on
  // the stack there is nothing to stop for but the hold toggle. An
  // opponent's item falls through to rule 6, so what stops End turn there
  // is Smart's own verdict and not a second one.
  if (g.endingTurn && (g.stackEmpty || g.ownsEveryStackItem)) {
    return !g.stackEmpty && g.holdPriority ? stop("hold-on") : "pass";
  }

  if (!g.stackEmpty) {
    // The hold toggle comes first (#7906, #7992, Ian 2026-12-24): while it
    // is on, smart auto-pass never skips a stack window, under the viewer's
    // own trigger or spell included, whatever answers_now says.
    if (g.holdPriority) return stop("hold-on");
    // #323: a stack that is entirely the viewer's own. Casting during
    // this step already answered the "give me the cursor here"
    // question the stops grid asks.
    //
    // #6523: a trigger is not a cast. Nobody chose to put it on the
    // stack, so when the top item is the viewer's own trigger and they
    // hold a move the server says answers now (answers_now: true, which
    // the server sets on a move aimed at that trigger: Strionic
    // Resonator or Lithoform Engine copying it, a Stifle of their own),
    // the carve-out holds instead of passing. The viewer's own spell on
    // top still passes, Resonator or not.
    //
    // #7859 (owner decision, 2026-12-24): Smart reads the viewer's own
    // trigger on top of an opponent's item the same way. The trigger
    // resolves first (CR 608.1), and the opponent's item can't resolve
    // until every player has passed with it on top (CR 117.4), so the
    // stop for it comes then. Careful still stops.
    //
    // #7992 (owner decision, 2026-12-24): with the viewer's own spell or
    // activated ability on top of an opponent's item, the server marks a
    // move aimed only at that item answers_now false (it is offered again
    // once the item is on top), so it is no response below. Any other move
    // keeps its verdict: a follow-up the viewer could put on top of its
    // own still stops them (Ian's caveat).
    if (g.ownsEveryStackItem || ((smart || g.endingTurn) && g.topIsOwnTrigger)) {
      if (!g.autoPassOwnStack) return stop("own-stack");
      return g.topIsOwnTrigger && g.matchedResponse ? stop("matched") : "pass";
    }
    // Something an opponent put up. Careful sees every one; Smart
    // holds only when there is an answer (#1307).
    if (g.passMode === "careful" && !g.endingTurn) return stop("careful");
    // #10138: the 3rd and later repeat of one trigger in one chain (Blood
    // Artist, Impact Tremors). Smart asked about the first two; the rest is
    // the same question. It still stops where ADR 0009 says an answer
    // matters most: the trigger aims at the viewer or their permanent.
    if (repeatPasses(g)) return "pass";
    if (g.hasResponse) return stop("response");
    if (smart && (g.bluffCounter || g.bluffInstant)) return bluff;
    return "pass";
  }

  // 7. Empty-stack key windows: attackers are in, or it is an
  // opponent's end step. Worth a stop for a real response even when
  // the step is not ticked. Always on in Smart and Careful (ADR 0143
  // §2.2): before it, turning smart auto-pass off to "see everything"
  // quietly dropped these stops.
  if (g.combatWindow || g.oppEndWindow) {
    if (g.hasResponse) return stop("response");
    if (smart && g.bluffInstant) return bluff;
  }
  // #4734 (ADR 0009's amendment of 2026-10-30): any other empty-stack
  // window holds for an answer the server says fits it, such as a
  // restrict row in an opponent's upkeep or a survive row in the
  // first-strike damage step. The server judged the window, so the
  // verdict is the whole test: a move with no verdict is not matched,
  // and a bluff has no place here.
  if (g.matchedResponse) return stop("matched");

  // 8. The stops grid. stepStopsOnlyWhenCanAct (#2871; until then
  // part of the old smartAutoPass setting) is the escape hatch: a stop the viewer
  // cannot act on is dead air. hasPlay counts lands and
  // sorcery-speed casts, and carries #328's block window and #599's
  // declare-attackers review window.
  //
  // ADR 0118 owner decision 8 ("stop if the engine may be wrong"): on
  // the viewer's own main phase, a spell the move list leaves out for
  // mana alone is not dead air while a manual mana source is out. The
  // engine may simply not see that mana, and Cast anyway exists for
  // exactly that, so the stop holds.
  if (g.stepStop === true) {
    const canAct = g.stepStopsOnlyWhenCanAct ? g.hasPlay || g.engineMayMissMana : true;
    if (canAct) return stop("step-stop");
  }

  return "pass";
}
