// S13.6 — intelligent priority auto-pass.
//
// The signals here are the ones that are not "which moves does the
// viewer have": an owed block (#328), a declaration to review (#599)
// and the loop breaker (#628). The move-list questions — is there a
// response, is there a play, is this a window worth asking in — moved
// to responseWindow.ts with #1307, which also stopped counting a mana
// ability as a response.
//
// The server is still authoritative for every action; this module
// exists purely to decide whether the client should auto-pass
// priority on the viewer's behalf.

import { freeCastOffer } from "./freeCastRequest";
import type { GameView } from "./protocol";
import { attackDeclaringSeatID, isActivePlayer } from "./turnSeats";

// owesBlockDecision reports whether the viewer is facing a
// declare-blockers decision they have not been given the chance to
// make: they're under attack and hold at least one creature that
// could legally block one of the attackers.
//
// #328. Blocking is a TURN-BASED ACTION (CR 509.1), not a response to
// anything, so no amount of "does this player have a legal response?"
// reasoning can see it — which is why every auto-pass gate in this
// module sailed straight through the one window a defending player
// cannot afford to lose. The reporter's replay has them passing
// declare_blockers 2ms after the snapshot arrived and dropping from
// 26 to 18 life against three unblocked attackers, with an untapped
// creature on the table the whole time.
//
// The answer is the server's: block legality is a rules question
// (CR 509.1a untapped, CR 509.1b evasion) and re-deriving it in
// TypeScript is how client and engine drift apart. The engine ships
// `turn.block_decision_seats` and this predicate just asks whether
// the viewer's seat is in it.
//
// Deliberately independent of who holds priority. The active player
// gets priority first on entering the step, so the defender's seat is
// listed before priority ever reaches them; the auto-pass effect
// needs the guard to already be true when it does.
//
// Kept as its own signal even though `legal_moves` now carries
// `block` moves too: this one has to be readable on a frame where the
// defender holds no priority, and the enumerator's answer is derived
// from the same server-side eligibility test anyway (#328), so the
// two cannot disagree.
export function owesBlockDecision(
  snap: GameView | null | undefined,
  viewerID: string | null,
): boolean {
  if (!snap || !viewerID) return false;
  const seats = snap.turn?.block_decision_seats;
  if (!seats || seats.length === 0) return false;
  const idx = snap.seats?.findIndex((s) => s.id === viewerID) ?? -1;
  if (idx < 0) return false;
  return seats.includes(idx);
}

// blockDeclarationPending reports whether the viewer is a defending
// player whose block declaration is still open (#1279). The engine
// completes a defender's declaration when they send finish_blocks, or
// — with nothing to block with — as the step begins; until then the
// attacker they face is neither blocked nor unblocked, and nothing that
// waits on the declaration (ninjutsu, "attacks and isn't blocked") can
// happen.
//
// Unlike owesBlockDecision this stays true for a defender with no
// legal block left: they still have to say they are done, and the
// "Done blocking" button is how they say it. Since #1501 nobody holds
// priority while a defender declares (CR 509.1), so that button is the
// ONLY way they say it; the last defender to finish hands the active
// player priority.
export function blockDeclarationPending(
  snap: GameView | null | undefined,
  viewerID: string | null,
): boolean {
  if (!snap || !viewerID) return false;
  const seats = snap.turn?.block_pending_seats;
  if (!seats || seats.length === 0) return false;
  const idx = snap.seats?.findIndex((s) => s.id === viewerID) ?? -1;
  if (idx < 0) return false;
  return seats.includes(idx);
}

// hasDeclaredAttackers reports whether the viewer is an active
// player, standing in their own declare-attackers step, with at least
// one attack already declared.
//
// #599. It is the attacking half of owesBlockDecision above, and it
// exists for the same reason: an auto-pass that closes a window the
// player cannot get back. The enumerator offers one attack move per
// ELIGIBLE creature (legal/combat.go, game.AttackerEligible), and
// declaring an attacker taps it, so a wide declaration removes every
// non-pass move the seat had. Smart auto-pass then reads "nothing to
// do", yields, and the cursor leaves the step — taking the #318
// cluster, and the Undo button inside it, with it.
//
// That undo is not a nicety. attackAll.ts sends ONE bulk
// declare_attackers precisely so a single undo restores declarations
// and tap state together; nothing else in the client can put a
// declared attacker back. Auto-passing out of the step the instant
// the declaration lands makes the feature's own escape hatch
// unreachable, which is how it shipped and why the e2e guard for it
// has failed every nightly since 2026-09-12.
//
// Deliberately NOT gated on the seat's undo budget. The budget is a
// server number the viewer may not be able to read on the frame that
// matters, an admin bypasses it entirely, and "let me look at the
// attack I just declared" is worth the window on its own.
export function hasDeclaredAttackers(
  snap: GameView | null | undefined,
  viewerID: string | null,
): boolean {
  if (!snap || !viewerID) return false;
  if (snap.turn?.step !== "declare_attackers") return false;
  if (!isActivePlayer(snap, viewerID)) return false;
  if (attackSettled(snap, viewerID)) return false;
  return (snap.battlefield?.cards ?? []).some(
    (c) => c.controller === viewerID && !!c.attacking_target,
  );
}

// attackSettled reports whether the viewer's team attack is past reviewing
// (#9438). Under shared team turns each teammate gets priority again once
// both have declared. The attack can't change then, and once someone has
// acted since, an undo can't take it back either, so there is nothing to
// hold for. Never true at another table.
export function attackSettled(snap: GameView | null | undefined, viewerID: string | null): boolean {
  if (!snap?.turn?.team_attack_declared) return false;
  return !!snap.seats?.find((s) => s.id === viewerID)?.undo_blocked;
}

// The combat window a "Remove from combat" was made in (#672).
//
// Taking the LAST attacker back out leaves the seat with nothing
// declared, so hasDeclaredAttackers goes false, the removed creature is
// still tapped, and smart auto-pass reads "nothing to do" and yields —
// closing the very step the player was fixing. The same hole as #599
// from the other side, and just as unreadable from the snapshot: no
// field says "a creature was pulled out of combat here". So the client
// remembers the one thing it knows, the turn and step it sent the verb
// in, and treats that window as held until the cursor leaves it.
let combatEditWindow: string | null = null;

function combatWindowKey(snap: GameView | null | undefined): string | null {
  if (!snap?.turn) return null;
  return `${snap.turn.number}:${snap.turn.step}`;
}

// holdCombatWindow records the window a combat edit was sent in.
export function holdCombatWindow(snap: GameView | null | undefined): void {
  combatEditWindow = combatWindowKey(snap);
}

// combatWindowHeld reports whether the viewer is in the window a combat
// edit was made in. It only ever asks for MORE time: it neither
// declares anything nor overrides a server refusal.
export function combatWindowHeld(snap: GameView | null | undefined): boolean {
  const key = combatWindowKey(snap);
  return key !== null && key === combatEditWindow;
}

// owesAttackRequirement reports whether the viewer is an active player
// in their declare-attackers step with a creature the server marks
// `must_attack` (#1571, CR 508.1d). The server refuses their pass then,
// so an automatic pass would only bounce — the attack is a decision
// the player owes, like #328's block decision. Read off the server's
// stamp; the client never derives a requirement.
export function owesAttackRequirement(
  snap: GameView | null | undefined,
  viewerID: string | null,
): boolean {
  if (!snap || !viewerID) return false;
  if (snap.turn?.step !== "declare_attackers") return false;
  if (!isActivePlayer(snap, viewerID)) return false;
  return (snap.battlefield?.cards ?? []).some((c) => c.controller === viewerID && !!c.must_attack);
}

// owesChosenDeclaration reports whether `seatID` is in the middle of an
// attack or block declaration another player chooses (#4154, Master
// Warcraft): the seat whose declaration is being chosen (its pass is
// the chooser's "done", never the seat's own), or the active player
// pointing the attackers another player chose (their pass declines
// the costs). Either way a pass is a decision a person makes, so
// autopass holds.
export function owesChosenDeclaration(
  snap: GameView | null | undefined,
  seatID: string | null,
): boolean {
  if (!snap || !seatID) return false;
  const step = snap.turn?.step;
  if (step !== "declare_attackers" && step !== "declare_blockers") return false;
  if (snap.player_controls?.some((pc) => pc.until === "declarations" && pc.controlled === seatID)) {
    return true;
  }
  if (step !== "declare_attackers" || snap.attack_handoff?.stage !== "targets") return false;
  // One player at a time, on a team too.
  return attackDeclaringSeatID(snap) === seatID;
}

// owesFreeCast reports whether the viewer holds a pass-closed free cast
// they can make right now (#3490): a rebound, suspend, discover or
// cascade card in exile whose grant the holder's next pass ends
// (`exile_play.closes_on_pass`). Passing IS the decline there, so an
// automatic pass 80 ms after "Cast it free" threw the cast away before
// the target picker had been answered, and the card stayed in exile.
// Holds autopass until the viewer casts or passes by hand ("next").
// A hand card under a LapseStaysInHand grant holds it the same way.
//
// `castable_here` is the server's per-viewer answer for timing, targets
// and cost, so a grant nothing can be cast under (no legal target) does
// not hold the pass: the window is dead and passing is harmless. A
// frame built for another seat carries the other seat's `player`.
export function owesFreeCast(snap: GameView | null | undefined, viewerID: string | null): boolean {
  if (!snap || !viewerID) return false;
  const exileCast = (snap.exile?.cards ?? []).some(
    (c) =>
      !!c.castable_here &&
      !!c.exile_play?.closes_on_pass &&
      (!c.exile_play.player || c.exile_play.player === viewerID),
  );
  if (exileCast) return true;
  // #3625: the hand twin (#3270, Buster Sword, Rishkar's Expertise). The
  // grant is not an `exile_play` block; the hand card carries
  // `closes_on_pass` and the granted free offer, which the server leaves
  // off once the engine would refuse the cast.
  const mine = snap.seats?.find((s) => s.id === viewerID);
  return (mine?.hand?.cards ?? []).some((c) => !!c.closes_on_pass && !!freeCastOffer(c));
}

// owesMiracleCast reports whether the viewer holds priority with a cast
// of a revealed miracle card for its miracle cost on offer (#6859,
// CR 702.94a). The miracle trigger has resolved and granted the cast, and
// the viewer's next pass ends the grant (the server's
// closeMiracleWindowLocked), so a pass made for them throws the card away
// after they said "yes, reveal it". The server offers the miracle cast
// (`alternative_cost` "miracle", or "granted-miracle" for a granted one)
// only under that live grant and only when it can be paid, so the move
// list is the whole test.
//
// Unlike owesFreeCast it is not rule 1: Skip to my turn still passes it
// (ADR 0143 §4.2), and only Smart and Careful hold for it.
export function owesMiracleCast(
  snap: GameView | null | undefined,
  viewerID: string | null,
): boolean {
  if (!snap || !viewerID) return false;
  return (snap.legal_moves ?? []).some((m) => {
    if (m.kind !== "cast" || m.player !== viewerID) return false;
    const key = m.params?.alternative_cost;
    return key === "miracle" || key === "granted-miracle";
  });
}

// autopassSuspended reports whether the server has told this table to
// stop passing AUTOMATICALLY (#628, CR 732).
//
// The engine raises `loop_notice` when one triggered ability has
// resolved 25 times in a turn with nobody casting, activating,
// answering a prompt or declaring a creature in between — a trigger
// loop, which with every seat on autopass is a tight
// pass → resolve → broadcast → pass spin that no one at the table can
// get out of except by finding the toggle mid-flight.
//
// Deliberately NOT a "can the viewer act" question, so it sits with
// the mulligan / game-over guards rather than with the stops grid:
// the suspension is table-wide, it outranks every gate including the
// autopass toggle itself, and it holds until a player makes a real
// decision. Pressing "next" by hand still passes — stopping the game
// is the server's job and it declines to.
export function autopassSuspended(snap: GameView | null | undefined): boolean {
  return !!snap?.loop_notice;
}

// loopNoticeText renders the banner line: "Mirror Engine — create a
// Spark has resolved 25 times this turn." The label already reads
// "<card> — <ability>" by catalog convention, so there is nothing to
// look up on the board. Empty string when nothing is suspected.
//
// A mandatory loop (#2506, CR 732.4) says what passing now means: it
// repeats unchanged, nobody has to break it, and one more time round
// is a draw.
export function loopNoticeText(snap: GameView | null | undefined): string {
  const n = snap?.loop_notice;
  if (!n) return "";
  const label = n.label || "An ability";
  const line = `${label} has resolved ${n.count} times this turn.`;
  if (!n.mandatory) return line;
  return `${line} Nothing can stop it: if everyone passes again, the game is a draw.`;
}

// loopCycleRunning reports whether the server is running a mandatory
// loop that ends (ADR 0253, #10139): every seat passes through it
// automatically until it ends. Nobody has a choice in it, so a pass is
// all anyone could do; the hold toggle and a pinned stop still keep the
// cursor (autopassDecision).
export function loopCycleRunning(snap: GameView | null | undefined): boolean {
  return snap?.loop_cycle?.outcome === "runs";
}

// loopCycleText renders the dock's line for a loop the server noticed
// (ADR 0253), or "" when there is none. `viewerID` decides "you".
export function loopCycleText(
  snap: GameView | null | undefined,
  viewerID: string | null | undefined,
): string {
  const c = snap?.loop_cycle;
  if (!c) return "";
  const name = c.name || "A loop";
  const who =
    c.controller && c.controller === viewerID
      ? "You"
      : (snap?.seats?.find((s) => s.id === c.controller)?.name ?? "A player");
  const net = c.net && c.net !== "no net change" ? ` Each time: ${c.net}.` : "";
  switch (c.outcome) {
    case "draw":
      return `${name} has come round ${c.iterations} times unchanged, and nothing can stop it. If everyone passes again, the game is a draw.`;
    case "runs":
      return `${name} is a loop nobody can stop, and it ends the game.${net} Passing for everyone until it ends.`;
    case "proposal":
      return who === "You"
        ? `You have repeated ${name} ${c.iterations} times. Play it once more and you can repeat it as often as you like.${net}`
        : `${who} is repeating ${name}. They can propose to repeat it, and you can accept or stop it.${net}`;
    default:
      return `${who} is repeating ${name}.${net}`;
  }
}

// Testing hook: retained as a no-op. The memo cache it used to clear
// went away with the card walk, but vitest teardowns still call it
// and a missing export is a worse failure than a no-op.
export function _resetCacheForTests(): void {
  combatEditWindow = null;
}
