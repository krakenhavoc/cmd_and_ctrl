// dockHint.ts — ADR 0111 §1, the action dock's status line: what
// pressing `next` will do. It reads public state only (the top of the
// stack and the step), so it says nothing a seat across the table
// could not work out from the same board.
//
// It names what happens once EVERY player passes, which is what a pass
// is for: with a spell on the stack the top item resolves, and with an
// empty stack the turn moves on. Your own pass alone only hands
// priority to the next seat, and the line does not pretend otherwise.
// One such hand-over is worth naming: a team's first player, on their own
// shared turn, passes to a teammate who still has the same main phase or
// attack to play (CR 805.4a, #9322).
//
// Every step-to-step line here is one the engine always takes:
//   - first strike is folded into "combat damage" (CR 510.4), because
//     whether the turn has a first-strike step depends on the board;
//   - declare attackers goes to end of combat when nothing attacked
//     (CR 508.8), and to declare blockers otherwise.

import { attackTargetsOwed, chosenAttacks, chosenAttacksCost } from "./attackHandoff";
import { anyPlayerWaiting, assistWaiting } from "./choiceDock";
import { commanderReturnWaiting, findCardView } from "./commanderReturn";
import { manaLostAtStepEnd } from "./manaPool";
import { openingRollStatus } from "./openingRoll";
import type { GameView } from "./protocol";
import { buildStackLane, stackSubject } from "./stackLane";
import { tableWaitLine } from "./tableWait";
import { activePlayers, attackDeclaringSeatID } from "./turnSeats";
import { STEP_LABELS, type StepID } from "./turn";

// The step an all-pass on an empty stack moves to, for every step that
// grants priority. Untap and cleanup grant none (CR 502.4, 514.3), so a
// pass there is not a thing the dock can offer.
const NEXT_STEP: Partial<Record<StepID, StepID | "next_turn">> = {
  upkeep: "draw",
  draw: "precombat_main",
  precombat_main: "begin_combat",
  begin_combat: "declare_attackers",
  // declare_attackers is decided by the board, below.
  declare_blockers: "combat_damage",
  first_strike_damage: "combat_damage",
  combat_damage: "end_combat",
  last_strike_damage: "end_combat",
  end_combat: "postcombat_main",
  postcombat_main: "end",
  end: "next_turn",
};

/**
 * passHint is the status line's "what does `next` do" sentence, or ""
 * when there is nothing to say: the viewer does not hold priority, the
 * opening hands are still being decided, or the step is one the client
 * does not know.
 *
 * #1501: one window is worth a line without priority. While defenders
 * declare blockers nobody holds priority (CR 509.1 takes the
 * declaration first), `next` is greyed for everyone, and the line says
 * who the table is waiting on. A defender still declaring has the
 * block request in the action bar instead, which hides this line.
 *
 * ADR 0121 §6: so is the opening roll. Nobody holds priority, and a
 * viewer with nothing to answer reads who the table is waiting for:
 * "Waiting for Bob and Dave to roll", then "Carol is choosing who goes
 * first". A seat with a die to roll, the host and the chooser have a
 * request in the action bar instead, which hides this line.
 *
 * #8786: so is any prompt the table waits for. Every pass is refused until
 * it is answered, so the line names who is answering.
 *
 * #8790: `attackersStaged` is primaryKind's. With creatures staged the
 * primary declares them before it passes, so the step it moves to is
 * declare blockers whatever has been declared so far.
 */
export function passHint(
  view: GameView | null | undefined,
  viewerHasPriority: boolean,
  attackersStaged = 0,
): string {
  if (view?.opening_roll) return openingRollStatus(view);
  if (!view || view.mulligans_open === true) return "";
  // ADR 0115 PR 5: CR 903.9a holds the whole boundary while an owner
  // decides, so nobody can usefully pass. The deciding seat has the
  // question in the action bar, which hides this line.
  const deciding = commanderReturnWaiting(view);
  if (deciding) return deciding;
  // ADR 0150 §5: an "unless any player pays" link holds the step while
  // one player decides. The player asked has it in the action bar.
  const offering = anyPlayerOfferWaiting(view);
  if (offering) return offering;
  // ADR 0150 §5: a cast parked on an assist helper. The helper has the
  // prompt and the caster a request with Cancel; this is the table's.
  const ask = view.pending_choices?.find((p) => p.assist);
  if (ask) return assistWaiting(ask, null, view.seats ?? []);
  // #7468: players choose for their triggers one at a time.
  const turns = triggerTurnsHint(view);
  if (turns) return turns;
  const waiting = tableWaitLine(view);
  if (waiting) return waiting;
  if (!viewerHasPriority) return blockWaitHint(view);

  const top = topOfStackName(view);
  if (top) return `passing lets ${top} resolve`;

  const step = view.turn?.step as StepID | undefined;
  if (!step) return "";
  const part = chosenAttackPart(view);
  if (part) return `${attackersStaged > 0 ? "attacking" : "passing"} ${part}`;
  const mate = teammateToFollow(view);
  if (mate) {
    const doing = step === "declare_attackers" && attackersStaged > 0 ? "attacking" : "passing";
    return `${doing} hands priority to ${mate}`;
  }
  if (step === "declare_attackers" && attackersStaged > 0) {
    return `attacking moves to ${STEP_LABELS.declare_blockers}`;
  }
  const next = step === "declare_attackers" ? afterDeclareAttackers(view) : NEXT_STEP[step];
  if (!next) return "";
  if (next === "next_turn") {
    return view.turn?.pass_hint === "your_turn_next"
      ? "passing starts your turn"
      : "passing ends the turn";
  }
  return `passing moves to ${STEP_LABELS[next]}`;
}

/**
 * PrimaryKind is what the dock's primary says it does (#3267):
 *   - "pass": something is on the stack, so a pass hands priority on and,
 *     once everyone passes, lets the top item resolve;
 *   - "noAttacks": declare attackers, creatures could attack and none
 *     has, so a pass declares no attackers and skips the rest of combat
 *     (CR 508.8);
 *   - "next": the stack is empty and an all-pass moves the game on;
 *   - "endsTurn" / "yourTurnNext" (#3826): a "next" the server marks as
 *     the last pass of the viewer's own turn, or the last one before it
 *     begins (`turn.pass_hint`), so the button says so.
 *   - "attack": declare attackers with creatures staged (#3266), so the
 *     primary sends them as one declaration and then passes.
 *
 * `attackersReady` is how many of the viewer's creatures could attack
 * right now, and `attackersStaged` how many they have staged: both 0
 * unless the viewer is the one declaring.
 */
export type PrimaryKind = "pass" | "next" | "endsTurn" | "yourTurnNext" | "noAttacks" | "attack";

export function primaryKind(
  view: GameView | null | undefined,
  attackersReady: number,
  attackersStaged = 0,
): PrimaryKind {
  if (!view) return "next";
  if (view.turn?.step === "declare_attackers" && attackersStaged > 0) return "attack";
  if (stackHolds(view)) return "pass";
  if (
    view.turn?.step === "declare_attackers" &&
    attackersReady > 0 &&
    afterDeclareAttackers(view) === "end_combat"
  ) {
    return "noAttacks";
  }
  // #3826: the engine says this pass ends your turn, or is the last one
  // before it begins. It already counts a stack, a skipped turn and an
  // extra turn, and is absent otherwise.
  if (view.turn?.pass_hint === "ends_turn") return "endsTurn";
  if (view.turn?.pass_hint === "your_turn_next") return "yourTurnNext";
  return "next";
}

// chosenAttackPart is what finishing the open part of a chosen attack does
// (Master Warcraft, #9633), or "" when none is open. No pass moves the step
// then. The declarer finishes one player's attackers, and that player
// confirms what they attack or, when it costs something, declines the
// costs. Call it with the viewer holding priority on an empty stack.
function chosenAttackPart(view: GameView): string {
  if (view.turn?.step !== "declare_attackers") return "";
  const stage = view.attack_handoff?.stage;
  const seatID = attackDeclaringSeatID(view);
  if (stage === "chosen" || !seatID) return "";
  if (stage === "targets") {
    if (!attackTargetsOwed(view, seatID)) return "";
    return chosenAttacksCost(view, chosenAttacks(view, seatID))
      ? "declines the costs"
      : "confirms these attacks";
  }
  const chosenFor = view.player_controls?.some(
    (c) => c.until === "declarations" && c.controlled === seatID,
  );
  // On a team the declarer may be choosing their own too, one part of two.
  const own =
    view.turn.active_team !== undefined &&
    view.declaration_controls?.filter((c) => c.attackers).at(-1)?.declarer === seatID;
  if (!chosenFor && !own) return "";
  const name = view.seats.find((s) => s.id === seatID)?.name || "another player";
  return `finishes choosing ${own ? "your" : `${name}'s`} attackers`;
}

// teammateToFollow names the teammate the viewer's pass hands priority to on
// their shared turn, or "". The active seat gets priority first in every
// step and after every resolution, so only its pass is the hand-over; the
// teammate's own pass goes to the other team. Call it with the viewer
// holding priority on an empty stack.
function teammateToFollow(view: GameView): string {
  const turn = view.turn;
  if (turn?.active_team === undefined || turn.priority_holder !== turn.active_seat) return "";
  // #9438: the teammate has declared too, so their attack is over.
  if (turn.team_attack_declared) return "";
  // #9440: another player chose the attackers, for both of them.
  if (view.attack_handoff?.stage === "chosen") return "";
  // Reversed, the next seat is an opponent (#6223).
  if (turn.turn_order_reversed) return "";
  const mate = activePlayers(view).find((p) => p.seat !== turn.active_seat && !p.eliminated);
  return mate?.name ?? "";
}

/**
 * primaryTitle is the primary's tooltip, before the key hint. A team's first
 * player declaring no attackers does not skip combat: their teammate is
 * offered the attack next (CR 805.10b).
 */
export function primaryTitle(kind: PrimaryKind, view: GameView | null | undefined): string {
  const part = view && kind !== "pass" && kind !== "attack" ? chosenAttackPart(view) : "";
  if (part) return `pass priority — this ${part}`;
  const mate = kind === "noAttacks" && view ? teammateToFollow(view) : "";
  return mate ? `attack with nothing — ${mate} may attack next` : primaryTitles[kind];
}

// poolLossNote is what the primary's tooltip adds when pressing it can
// end the step with mana in the viewer's pool that the step's end takes
// away (#9866, CR 106.4, CR 500.5): " · 3 floating mana empties when the
// step ends". "" when the press can't end the step (a stack to resolve,
// attackers to declare, an attack part to finish) or nothing would be
// lost. Mana the server marks `keeps` (Birgi, Upwelling) isn't counted.
export function poolLossNote(
  kind: PrimaryKind,
  view: GameView | null | undefined,
  viewerID: string | null | undefined,
): string {
  if (!view || !viewerID || kind === "pass" || kind === "attack") return "";
  if (chosenAttackPart(view)) return "";
  const seat = view.seats?.find((s) => s.id === viewerID);
  const n = manaLostAtStepEnd(seat?.mana_pool);
  if (n === 0) return "";
  return ` · ${n} floating mana ${n === 1 ? "empties" : "empty"} when the step ends`;
}

// primaryTitles is each kind's tooltip, for a table without shared turns.
export const primaryTitles: Record<PrimaryKind, string> = {
  pass: "pass priority — once everyone passes, the top of the stack resolves",
  next: "pass priority — once everyone passes, the game moves to the next step",
  endsTurn:
    "pass priority — this is your last chance this turn; once everyone passes, your turn ends",
  yourTurnNext:
    "pass priority — this is your last pass before your turn; once everyone passes, your turn begins",
  noAttacks: "attack with nothing and skip the rest of combat",
  attack: "declare the creatures you picked as attackers, then pass priority",
};

function stackHolds(view: GameView): boolean {
  return (view.stack_items?.length ?? 0) > 0 || (view.stack?.count ?? 0) > 0;
}

// anyPlayerOfferWaiting is "Carol is deciding whether to pay {2} (Bob's
// Rhystic Tutor)" while an any-player link is open, or "". Public state
// only: every seat's view carries the link and its chooser.
function anyPlayerOfferWaiting(view: GameView): string {
  const c = view.pending_choices?.find((p) => p.any_player_offer);
  if (!c) return "";
  const name = findCardView(view, c.source)?.name || "a card";
  return anyPlayerWaiting(c, view.seats ?? [], name, view.battlefield?.cards);
}

// triggerTurnsHint says whose triggers' targets and modes are being
// chosen while a later player's wait (#7468), or "". It names whose
// triggers they are, not who answers, which can be another player.
function triggerTurnsHint(view: GameView): string {
  const t = view.trigger_turns;
  if (!t) return "";
  const whose = (id: string) =>
    `${view.seats?.find((s) => s.id === id)?.name ?? "another player"}'s`;
  return `choosing for ${whose(t.choosing)} triggers, then ${t.waiting.map(whose).join(", then ")}`;
}

// blockWaitHint names the defenders still declaring blockers while
// priority is parked for them (#1501), or "" in every other window.
function blockWaitHint(view: GameView): string {
  const turn = view.turn;
  if (turn?.step !== "declare_blockers" || (turn.priority_holder ?? -1) >= 0) return "";
  const names = (turn.block_pending_seats ?? [])
    .map((i) => view.seats?.[i]?.name)
    .filter((n): n is string => !!n);
  if (names.length === 0) return "";
  const who =
    names.length === 1
      ? names[0]
      : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
  return `waiting for ${who} to declare blockers`;
}

function topOfStackName(view: GameView): string {
  if (!stackHolds(view)) return "";
  const model = buildStackLane({
    stack: view.stack,
    stackItems: view.stack_items,
    pendingTriggers: view.pending_triggers,
    seats: view.seats,
    battlefield: view.battlefield,
    exile: view.exile,
    planes: view.planechase?.face_up,
    viewerID: null,
    priorityHolder: null,
    splitSecondActive: view.split_second_active === true,
  });
  const top = model.stackItems[0];
  return top ? stackSubject(top) : "";
}

// CR 508.8: with no attackers declared, the declare blockers and
// combat damage steps are skipped.
function afterDeclareAttackers(view: GameView): StepID {
  const attacking = (view.battlefield?.cards ?? []).some((c) => !!c.attacking_target);
  return attacking ? "declare_blockers" : "end_combat";
}
