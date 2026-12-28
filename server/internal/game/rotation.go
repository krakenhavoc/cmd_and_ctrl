package game

import (
	"log/slog"

	"github.com/google/uuid"
)

// rotation.go is the single turn-rotation seam (ADR 0059 Decision 6,
// #766). Every way a turn can end goes through it:
//
//   - the cursor walking past cleanup (advanceCursorLocked),
//   - the active player leaving the game (advancePastEliminatedLocked,
//     reached from Concede and from the SBA loss pass),
//   - the sandbox pass_turn verb (PassTurn).
//
// Before this seam the last two wrote the next seat's Untap into
// g.Turn by hand. The departed player's turn never ran its cleanup
// sweep, the per-turn caches were not reset, and its attackers stayed
// in combat — so an attacker of a player who had conceded hit the next
// player again in that player's own combat damage step (#766).
//
// The constraint every caller honours: beginNextTurnLocked and the
// step entry hooks that follow it never run inside a resolving
// callback, a replacement's Apply, or a prompt continuation that is
// still part of a resolution. Beginning a turn untaps, resets the
// per-turn state, announces steps and queues upkeep triggers, and none
// of that may happen in the middle of a spell. The callers today are
// the cursor advance, an SBA pass and a player action (Concede,
// PassTurn), which are all action boundaries. A state-based loss during
// a resolution sets a flag (Player.AttemptedEmptyDraw, or life at 0)
// that the next SBA pass reads. An effect loss (ADR 0057,
// LoseTheGameForEffect) takes the player out at once, and when that
// player is the active one it defers the rotation the same way
// (Game.ActiveSeatLeftPending, consumed by the SBA loss pass, which is
// the resolution bookend's or a later prompt answer's). A new caller
// that can be reached mid-resolution must defer the same way.
//
// The seam can pause for exactly one question (ADR 0188 Decision 12,
// turn_skip_order.go): which skip takes an extra turn when the player
// owes "skip your next turn" and an extra-turn skip applies too. Because
// the seam only runs at action boundaries, so does the pause.
// beginNextTurnLocked splits into closeTurnLocked (once per ended turn)
// and chooseNextTurnLocked (the selection loop, re-run by the answer),
// and reports paused; while Game.TurnChangePending is set no step entry
// hook runs and advancePastEliminatedLocked does not rotate again.

// sweepTurnEndLocked is the non-interactive part of the cleanup step
// (CR 514.2): marked damage and deathtouch marks are removed, and
// "until end of turn" and "this turn" effects end. The cleanup step runs
// it once the hand-size discard is done (CR 514.1, exitCleanupStepLocked),
// and a turn that ends early runs exactly the same sweep.
//
// Every "this turn" registry sweeps here. ADR 0057's granted "can't
// lose / can't win this turn" gates ride Player.Statics (its
// 2026-09-24 amendment) and end in ClearEndOfTurnScopedStaticsLocked
// below, which is also where ADR 0045's until-end-of-turn block rules
// end since ADR 0041 phase 3 tier 3b (#1497) made them ScopedEffect
// records too.
//
// Idempotent: CR 514.3a's second cleanup step runs it again (#661),
// and a player leaving during a discard pause runs it once more.
//
// Not safe in the middle of a state-based action pass: the lethal
// damage and deathtouch SBAs (CR 704.5g/h) read the marks this clears.
// A player who loses in an SBA pass leaves at once, but the turn does
// not end until repeated SBA passes have settled. A lord dying in one
// pass can make another creature lethally damaged on the next pass;
// runStateChecksLocked waits for that before rotating.
//
// Must run BEFORE the cursor moves to the next turn: every per-turn
// duration must assess the turn that is ending, and an "until end of
// turn" continuous effect ends at that turn's cleanup step, not at the
// start of the next one.
//
// Caller must hold g.mu.
func (g *Game) sweepTurnEndLocked() {
	// CR 514.2: damage marked on permanents is removed. The
	// lethal-damage SBA from S13.1 reads DamageMarked, so clearing it
	// here means the per-turn damage doesn't carry over into the next
	// turn.
	//
	// S18 sub-PR 3: MarkedLethalByDeathtouch is the companion flag
	// (CR 702.2c) set by combat damage from deathtouch sources. Same
	// per-turn scope as DamageMarked, cleared at the same site — and,
	// since #816, by the same helper the battlefield exit uses, so the
	// two places that clear marked damage cannot disagree about what
	// clearing means.
	// The exemption below reads the layered ability key, so catch the
	// layers up first rather than trust a stale cache.
	g.RecomputeLayersIfStaleLocked()
	// S82 #6479: "until end of turn" effects on graveyard cards end
	// (graveyard_becomes.go).
	if len(g.TurnTally.GraveyardBecomes) > 0 {
		g.TurnTally.GraveyardBecomes = nil
		g.layerVersion.Add(1)
	}
	// S10-20: and the turn's edits to players' names (player_name_edit.go).
	if len(g.TurnTally.PlayerNameEdits) > 0 {
		g.TurnTally.PlayerNameEdits = nil
		g.layerVersion.Add(1)
	}
	keepAll, keepFor := g.cleanupDamageScopesLocked()
	for i := range g.Battlefield.Cards {
		// #2058: Ancient Adamantoise's printed "damage isn't removed
		// from this creature during cleanup steps".
		if g.Battlefield.Cards[i].keepsDamageThroughCleanup() ||
			keepsDamageBySomeoneElse(&g.Battlefield.Cards[i], keepAll, keepFor) {
			continue
		}
		clearBattlefieldDamage(&g.Battlefield.Cards[i])
	}
	// CR 514.2 names phased-out permanents too, and a phased-out
	// permanent's statics do nothing (CR 702.26b), so none is exempt.
	if g.PhasedOut != nil {
		for i := range g.PhasedOut.Cards {
			clearBattlefieldDamage(&g.PhasedOut.Cards[i])
		}
	}
	// #667 / CR 701.19a: a regeneration shield lasts until it is used
	// or until the turn ends, and this is the second of those. Swept
	// beside the marked damage because they are the same kind of
	// thing — per-turn state on one permanent — and because a shield
	// that outlived its turn would save a creature next turn from a
	// destruction nobody paid for.
	g.clearRegenerationShieldsLocked()
	// #2695 / CR 702.171: "becomes saddled until end of turn" ends here.
	g.clearSaddledLocked()
	// S82 seam S11-04: and the artist credits and expansion symbols an
	// effect changed until end of turn.
	g.clearPrintingOverridesLocked()
	// CR 514.2: "until end of turn" abilities an effect gave cards in
	// graveyards end here (Cursecloth Wrappings' embalm).
	g.clearTurnGraveyardGrantsLocked()
	// S17 sub-PR 5's "until end of turn" REPLACEMENT effects (Fog's
	// prevent-all-combat-damage, a prevention shield) and #750's
	// until-end-of-turn BLOCK rules ("this creature can't block this
	// turn") are both ScopedEffect records since ADR 0041 tier 3b
	// (#1497, ADR 0045 addendum Decision 11 for the block rules), and
	// end in the duration sweep below with every other continuous
	// effect a spell created — a block rule is not something the layers
	// apply, but it is swept on the same schedule, because its record
	// carries the same Duration.
	// S32: "until end of turn" CONTINUOUS effects (Giant Growth's
	// +3/+3, Overrun's trample grant) expire here for the same reason
	// and by the same rule — CR 514.2 ends them during the cleanup
	// step, after the turn-based discard. This is also what makes a
	// grant created during the END step end this turn rather than
	// next: the end step is not the end of the turn, so the cleanup
	// sweep such a grant meets is this turn's own.
	//
	// S38 (ADR 0063): the same sweep now walks every CR 611.2
	// duration, and the argument is what tells `durationExpiredLocked`
	// that the current moment is a cleanup step. A "for as long as ~"
	// or "until your next turn" effect passing through here is not
	// ended by this turn being over — one function decides, and for
	// those two it says no.
	g.ClearEndOfTurnScopedStaticsLocked()
	// S21 sub-PR 6, ADR 0066: granted cast and play permissions ("you
	// may play it this turn") lapse here for the same reason — the
	// turn they were granted for is over. The exiled card stays
	// exiled; it just stops being playable. Hygiene rather than
	// correctness: an expired permission is already refused.
	//
	// #945: through the same ADR 0063 Duration and the same
	// durationExpiredLocked the statics above just ran, with the same
	// `true` — this moment is a cleanup step, and that is the only
	// thing the sweep has to tell it.
	g.sweepCastPermissionsLocked(true)
	// S10-16: a card that became another card until end of turn
	// (Standard Procedure) is its own card again.
	g.sweepCastAsUntilEndOfTurnLocked()
	// #663: an event-conditioned delayed trigger is "this turn" —
	// "when you NEXT cast an instant or sorcery spell THIS TURN" —
	// and CR 514.2 ends it here whether or not the cast it was
	// waiting for ever happened. Step-conditioned triggers carry no
	// duration and are untouched.
	g.clearExpiredDelayedTriggersLocked(true)
}

// beginNextTurnLocked picks the next turn and stamps the cursor on
// that seat's Untap, then runs the turn-began hook. It does not run
// the step entry hooks: callers do, as they did before the seam
// existed (the cursor advance's caller, advancePastEliminatedLocked,
// PassTurn).
//
// The next turn is the most recently queued extra turn of a seat still
// in the game (CR 500.7, extra_turns.go), when there is one. Otherwise
// it is the next NORMAL turn: the next seat after Turn.OrderSeat that is
// still in the game. OrderSeat is the seat whose normal turn this is, or
// was before the extra turns began, so rotation resumes where the
// extra turns interrupted it. A seat that has left is passed over (CR
// 800.4k: that player's turn doesn't begin), and Turn.Round still
// goes up when the rotation returns to the game's starting seat, so it
// keeps counting full table rotations whether or not that seat is still
// playing. An extra turn never moves Round.
//
// A cleanup-discard pause cannot outlive its turn: the discard belongs
// to the turn that ended, so DiscardPending is dropped. In ordinary
// play it is already empty here (the cleanup hook advances only once
// it drains); the early ways out of a turn are what can leave it set.
//
// paused reports that the choice is waiting on a question (ADR 0188
// Decision 12, turn_skip_order.go): the old turn has closed, nothing
// has begun, and Game.TurnChangePending is set. A caller that sees it
// must not run the step entry hooks — runStepEntryHooksLocked also
// refuses while the flag is set, so a caller that forgets is a no-op
// rather than a step of a turn that has not begun. The answer's resume
// chooses the turn and runs them.
//
// Caller must hold g.mu.
func (g *Game) beginNextTurnLocked() (paused bool) {
	if len(g.Seats) == 0 {
		return false
	}
	g.closeTurnLocked()
	return g.chooseNextTurnLocked()
}

// closeTurnLocked is the part of a turn change that runs once per
// ended turn, before any candidate turn is chosen (ADR 0188 Decision
// 12). A turn change that pauses for the which-skip question has run it
// already, so the resume does not run it again.
//
// Caller must hold g.mu.
func (g *Game) closeTurnLocked() {
	// ADR 0167 §2: a turn-long player control ends as the next turn
	// begins (CR 723.1), and queues the extra turn it owes before the
	// next turn is chosen below.
	g.endTurnControlsLocked()
	// #3999: and a combat-phase control whose phase the turn ended
	// during (CR 724.1) never reaches the combat phase's own end hook.
	g.endCombatControlsLocked()
	// #4154: every "you choose which creatures attack / block" effect
	// is for this turn at most.
	g.endDeclarationControlsLocked(true)
	g.AttackHandoff = nil
	// ADR 0108 §6: the turn that is ending is its player's last turn
	// from here on. Before g.Turn and the tally are replaced.
	g.recordLastTurnAttacksLocked()
	// #1997: and whether its player cast a spell or put a nontoken
	// permanent onto the battlefield (Arboria).
	g.recordLastTurnCastOrPutLocked()
	// S8-30: and how many lands entered under them and cards they drew
	// (Simic, Value Engine).
	g.recordLastTurnLandsAndDrawsLocked()
	// And who drew a card during it (Mine Is the Only Truth).
	g.recordDrewLastTurnLocked()
	// #5652: and "since your last turn" starts over for its player.
	g.resetSinceLastTurnLocked()
	// ADR 0132, CR 502.2: and the spells its active player cast, which
	// the NEXT untap step's day/night check reads.
	g.recordPrevTurnSpellsLocked()
}

// chooseNextTurnLocked is the selection loop: the queued extra turns,
// then normal rotation, then startTurnLocked. It reports paused when an
// extra turn is waiting on the which-skip question (ADR 0188 Decision
// 12); the cursor is then left where the old turn left it, with nobody
// holding priority.
//
// Caller must hold g.mu.
func (g *Game) chooseNextTurnLocked() (paused bool) {
	return g.chooseNextTurnExceptLocked(nil)
}

// chooseNextTurnExceptLocked is chooseNextTurnLocked with the Time Vault
// offers already declined for the candidate turn (#6226,
// turn_skip_offer.go): those sources are not asked again.
//
// Caller must hold g.mu.
func (g *Game) chooseNextTurnExceptLocked(declined []uuid.UUID) (paused bool) {
	n := len(g.Seats)
	if n == 0 {
		return false
	}
	et, ok, paused := g.popExtraTurnLocked()
	if paused {
		return true
	}
	if ok && g.offerTurnSkipLocked(et.Seat, declined) {
		// #6226: the extra turn waits on the offer, back on top of the
		// queue for the resume to pop again (pauseForTurnSkipOrderLocked's
		// fresh-slice rule).
		queue := make([]ExtraTurn, len(g.ExtraTurns))
		copy(queue, g.ExtraTurns)
		g.ExtraTurns = append(queue, et)
		return true
	}
	if ok {
		g.Turn = Turn{
			Seq:            g.Turn.Seq + 1,
			Round:          g.Turn.Round,
			ActiveSeat:     et.Seat,
			PriorityHolder: initialPriorityHolder(StepUntap, et.Seat),
			Phase:          PhaseOf(StepUntap),
			Step:           StepUntap,
			Extra:          true,
			ExtraRef:       et.Ref,
			OrderSeat:      g.Turn.OrderSeat,
		}
		g.startTurnLocked(et.Effects)
		return false
	}
	from := g.Turn
	from.Step = StepCleanup
	if from.Extra {
		// Normal rotation resumes from the seat whose normal turn the
		// extra turns followed. On a normal turn OrderSeat is the
		// active seat, so this changes nothing there.
		from.ActiveSeat = from.OrderSeat
	}
	next := from.advance(n, g.StartingSeat, g.turnOrderStepLocked())
	// ADR 0188 Decision 1: the walk passes a seat that has left, and a
	// seat that owes a skip (CR 614.10), the same way. Every pass spends
	// a charge or drops a departed seat, so the walk is finite; the
	// guard turns a bug into a logged fault instead of a hang.
	guard := n + g.totalTurnSkipsLocked() + len(g.ExtraTurns) + 1
	prev, walked := from, false
	for i := 0; next.ActiveSeat >= 0 && next.ActiveSeat < n; i++ {
		seat := next.ActiveSeat
		if g.Seats[seat].Eliminated {
			// CR 800.4m: an effect that lasts "until that player's next
			// turn" lasts until the turn that WOULD have begun. Counting
			// the skipped seat's never-taken turn here is what ends such
			// an effect at the right moment instead of leaving it live
			// for the rest of the game (ADR 0063 Decision 3).
			g.noteTurnBegunLocked(seat)
			// CR 800.4k: their turn doesn't begin, so a debt they owe
			// can never be spent.
			g.dropTurnSkipsOfSeatLocked(seat)
		} else if g.teamTurnPassesSeatLocked(seat) {
			// CR 805.4 (ADR 0248 §7): the team takes its turn on its
			// primary player's seat; this seat's turn is that one.
		} else if source, ok := g.consumeTurnSkipLocked(seat); ok {
			// CR 614.10a: a skipped turn is not taken. It does not
			// count toward TurnsBegun (nothing began), so "until your
			// next turn" waits for the first turn that is not skipped.
			g.emitTurnSkippedLocked(seat, source, 0)
		} else {
			break
		}
		if i+1 >= guard {
			slog.Error("turn rotation did not settle", "seat", seat, "guard", guard)
			break
		}
		// Wrap again from this seat's (never-taken) cleanup.
		skipped := next
		skipped.Step = StepCleanup
		prev, walked = skipped, true
		next = skipped.advance(n, g.StartingSeat, g.turnOrderStepLocked())
	}
	// #6226: "If you would begin your turn …, you may skip that turn
	// instead" (Time Vault) asks before the turn begins. The cursor is
	// left on the walk's last passed seat, so the resume lands on this
	// same candidate without passing (and counting) those seats twice.
	if next.ActiveSeat >= 0 && next.ActiveSeat < n && g.offerTurnSkipLocked(next.ActiveSeat, declined) {
		if walked {
			prev.Seq = g.Turn.Seq
			prev.PriorityHolder = NoPriority
			g.Turn = prev
		}
		return true
	}
	// Seats skipped under CR 800.4k never take a turn. advance is also
	// the fixed-sequence cursor helper, so it tentatively increments Seq
	// while walking them; collapse that walk to the one turn that really
	// begins. TurnsBegun above still records each turn that would have
	// begun for duration purposes.
	next.Seq = g.Turn.Seq + 1
	g.Turn = next
	g.startTurnLocked(nil)
	return false
}

// startTurnLocked is the tail both kinds of turn share once the cursor
// has been stamped on the new turn's untap step: the old turn's
// cleanup-discard pause is dropped, the turn plan is refilled from the
// template, the seat's turn is counted, delayed
// triggers bound to an extra turn that can no longer happen are swept,
// and the per-turn resets run. `extraEffects` are the rules effects
// queued with an extra turn (ExtraTurn.Effects, ADR 0188 Decision 3b):
// they start with the turn, last until its end, and are registered after
// the per-turn resets so no turn-began sweep can remove them.
//
// Caller must hold g.mu.
func (g *Game) startTurnLocked(extraEffects []ScopedEffect) {
	g.DiscardPending = nil
	// ADR 0059 Decision 3: a new turn plans the template again, which
	// also drops any added phase the old turn never reached.
	g.resetTurnPlanLocked()
	g.noteTurnBegunLocked(g.Turn.ActiveSeat)
	// #6164: every player's life total as this turn began.
	g.stampLifeAsTurnBeganLocked()
	// S79 (#5075): "skips all combat phases of their next turn" arms as
	// that player's turn really begins (skip_combat_phases.go).
	g.armCombatSkipsLocked()
	// #5838: a "skips their next combat phase" record of a player who has
	// left goes as a turn begins (skip_next_combat_phase.go).
	g.sweepLeftPlayersNextCombatSkipsLocked()
	// #6144: the same for "skip your next untap/draw step"
	// (skip_next_step.go).
	g.sweepLeftPlayersNextStepSkipsLocked()
	// #6226: "skips each <step or phase> this turn" ends with its turn
	// (skip_this_turn.go).
	g.sweepSkipThisTurnLocked()
	// #4973: an extra turn that really begins (CR 500.7) — the one
	// count "haven't begun an extra turn this game" reads.
	// CR 805.8: under shared team turns the team takes it, so it begins
	// for each of its players.
	if s := g.Turn.ActiveSeat; g.Turn.Extra && s >= 0 && s < len(g.Seats) && g.Seats[s] != nil {
		g.Seats[s].ExtraTurnsBegun++
		for _, q := range g.activeTeammatesLocked() {
			q.ExtraTurnsBegun++
		}
	}
	// CR 901.6: the planar controller is whoever the active player is.
	g.followActivePlayerAsPlanarControllerLocked()
	g.sweepUnreachableBoundTriggersLocked()
	// ADR 0167 §2: a turn-long player control waiting for this player's
	// turn begins with it, before any step entry hook asks them
	// anything. Only a turn that really begins gets here (CR 723.1b).
	g.beginTurnControlsLocked()
	g.onTurnBeganLocked()
	g.registerExtraTurnEffectsLocked(extraEffects)
}

// noteTurnBegunLocked bumps `Player.TurnsBegun` for the seat whose
// turn is beginning (ADR 0059 Decision 1, implemented here for
// ADR 0063 / #755).
//
// It is the counter "until your next turn" ends on, and the reason it
// exists rather than arithmetic on `Turn.Round` is that Turn.Round
// counts ROUNDS: all four seats in a Commander game share one number,
// so "your next turn" cannot be expressed with it.
//
// Caller must hold g.mu.
func (g *Game) noteTurnBegunLocked(seat int) {
	if seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return
	}
	g.Seats[seat].TurnsBegun++
	if g.Seats[seat].Eliminated {
		g.releasePhasedOutOfDepartedLocked(g.Seats[seat].ID)
	}
	// CR 805.4 (ADR 0248 §7): the team's turn is each of its players'
	// turn, so "until your next turn" ends for both.
	for _, q := range g.sharedTeammatesLocked(g.Seats[seat]) {
		q.TurnsBegun++
	}
	// CR 801.2c (ADR 0250 §3): who is within each player's range of
	// influence is fixed as each turn begins.
	g.noteInfluenceSeatsLocked()
}

// onTurnBeganLocked clears the per-turn caches as a turn begins. It
// runs from beginNextTurnLocked only, so it runs exactly once per turn
// and needs no "did the seat change?" test: before the rotation seam
// it compared seats, which skipped the resets whenever a seat's turn
// followed a turn of the same seat.
//
// Flushes `LoyaltyActivatedThisTurn` (CR 606.3 — once per turn per
// planeswalker), the spell, land and draw tallies, and the TurnTally.
// It is the home for any other "reset on new turn" cache the engine
// grows. Caller must hold g.mu.
func (g *Game) onTurnBeganLocked() {
	// S25 (#77): invalidate the layer cache. A continuous effect
	// whose AppliesTo reads the TURN rather than the battlefield —
	// Zurgo Helmsmasher's "during your turn, ~ has indestructible" is
	// the first in the catalog — changes its answer here and nowhere
	// else, so nothing would otherwise mark the cached
	// characteristics stale and the keyword would stick around on the
	// wrong player's turn.
	//
	// This is the bump layer_listener.go's header predicted and
	// deliberately deferred ("Step / phase advance … when they
	// arrive in a later sprint, advance the version inside the
	// step-advance helper directly — no event for it today"). It
	// lands here rather than in the listener for the reason that note
	// gives: there is no event for a turn change to listen to.
	//
	// Cost is one recompute per turn, against a cache that is already
	// invalidated by every zone move and every counter placed.
	g.layerVersion.Add(1)
	// ADR 0066 amendment 2026-10-15 (#3769): "put into a graveyard this
	// turn" ends as the turn does. Every seat's graveyard, not the
	// active player's alone — Banon reads a card an opponent's effect
	// put into YOUR graveyard just as well.
	g.clearGraveyardArrivalsLocked()
	// #6098: and so does "cast this turn".
	g.clearCastThisTurnLocked()
	// S38 (ADR 0063 Decision 2): "until your next turn" ends as that
	// player's turn BEGINS. This hook runs from beginNextTurnLocked
	// after the cursor is stamped on the new seat's untap step and
	// before the step entry hooks untap anything, which is exactly
	// CR 500.1 + CR 502.1: the turn has begun, and the untapping
	// happens inside it. Putting the sweep in the untap turn-based
	// action instead would order it against "doesn't untap" effects
	// for no reason (ADR 0058).
	g.ClearExpiredScopedStaticsLocked()
	// #945: and the granted cast permissions, for the same reason and
	// at the same boundary. "Until the end of your next turn" is the
	// clause that needs it — Reckless Impulse's grant is stamped
	// against a turn that has not happened yet, so the cleanup sweep
	// of every turn before it leaves the grant alone and this is the
	// backstop for a turn that ended without one (ADR 0059
	// Decision 6).
	g.sweepCastPermissionsLocked(false)
	// #1598: and goad, per goader — CR 701.15a's "until your next turn"
	// is the same boundary, and a creature goaded by two players loses
	// only the goad of the player whose turn is beginning.
	g.sweepExpiredGoadsLocked()
	// ADR 0139 (#2796): and the delayed triggers with a stated
	// duration, at the same boundary. "Until your next turn, whenever a
	// creature attacks you …" (Jace, Reality Sculptor's −3) is the
	// first delayed trigger whose duration ends as a turn BEGINS; the
	// cleanup sweep alone left it queued through its controller's whole
	// next turn.
	g.clearExpiredDelayedTriggersLocked(false)
	if g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) && g.Seats[g.Turn.ActiveSeat] != nil {
		active := g.Seats[g.Turn.ActiveSeat]
		active.UndosRemaining = g.Settings.UndoLimit
		// ADR 0248 §7: the team's turn began for each of its players.
		team := map[uuid.UUID]bool{active.ID: true}
		for _, q := range g.activeTeammatesLocked() {
			q.UndosRemaining = g.Settings.UndoLimit
			team[q.ID] = true
		}
		// CR 302.6 keys summoning sickness to the controller's most
		// recent turn beginning, not to the untap action. A skipped or
		// canceled untap step (Stasis) must not leave last turn's
		// creatures sick.
		// Phased-out permanents are still permanents and keep their
		// state (CR 702.26d). Clear both slices here so one that phases
		// in during the upcoming untap step does not retain last turn's
		// marker merely because it was temporarily absent from the
		// battlefield slice at this boundary.
		for _, zone := range []*Zone{g.Battlefield, g.PhasedOut} {
			if zone == nil {
				continue
			}
			for i := range zone.Cards {
				if team[zone.Cards[i].Controller] {
					zone.Cards[i].SummonedThisTurn = false
				}
			}
		}
	}
	if g.LoyaltyActivatedThisTurn != nil {
		g.LoyaltyActivatedThisTurn = nil
	}
	g.LoyaltyActivatedTwiceThisTurn = nil
	g.LoyaltyExtraActivationsThisTurn = nil
	g.LoyaltyExtraActivationsUsedThisTurn = nil
	g.LoyaltyTwiceThisTurn = nil
	g.TapForeignLandsThisTurn = nil
	g.LoyaltyPermanentTwiceThisTurn = nil
	g.LoyaltyPermanentExtraThisTurn = nil
	g.LoyaltyPermanentExtraUsedThisTurn = nil
	if g.SpellsCastThisTurn != nil {
		g.SpellsCastThisTurn = nil
	}
	if g.ForetoldThisTurn != nil {
		g.ForetoldThisTurn = nil
	}
	g.DilemmasFacedThisTurn = nil
	g.PilesOrGuessesThisTurn = nil
	if g.LandsPlayedThisTurn != nil {
		g.LandsPlayedThisTurn = nil
	}
	// #500: one-turn "play an additional land this turn" grants
	// expire here with the tally they were raising the ceiling over.
	// A permanent's standing grant is derived from the battlefield
	// every time it's asked, so it has nothing to reset.
	if g.ExtraLandDropsThisTurn != nil {
		g.ExtraLandDropsThisTurn = nil
	}
	if g.DrawnThisTurn != nil {
		g.DrawnThisTurn = nil
	}
	g.resetTurnTallyLocked()
	// #1255: last-known information for spells that left the stack
	// this turn. Nothing can still name one — the stack is empty at a
	// turn boundary, and every copy effect that names a spell was on it.
	g.clearLastKnownStackLocked()
	// #1379: the same argument for permanents that left the
	// battlefield — whatever referred to one was on the stack.
	g.clearLastKnownPermanentsLocked()
	// #1181: the per-turn half of the activation record dies with the
	// turn it counted. The game-lifetime half does not — "activate
	// each exhaust ability only once" is a claim about the whole game,
	// which is the reason the two scopes are separate maps.
	g.resetActivationTurnTallyLocked()
	label := ""
	if g.Turn.Extra {
		label = "extra"
	}
	g.EmitEvent(Event{
		Kind:   EventTurnBegan,
		Actor:  g.Seats[g.Turn.ActiveSeat].ID,
		Amount: g.Turn.Seq,
		Label:  label,
	})
}

// advancePastEliminatedLocked moves play on after a player has left
// the game. Called once per batch of departures, and only when the
// game goes on: from settleDeparturesLocked (Concede, or an effect
// loss by a player who is not the active one — ADR 0057), or from
// runStateChecksLocked after repeated state-based action passes settle.
//
// If the active seat is still in the game, the only work is priority:
// a holder who has left hands it back to the active seat (priority
// always defaults to active at step boundaries). NoPriority (Untap,
// Cleanup) is left alone.
//
// If the active seat has left, the rest of its turn ends at once: the
// attackers and blockers leave combat, the cleanup sweep runs, and the
// next turn begins through the rotation seam, then its step entry
// hooks run (the auto-untap walks the cursor on to Upkeep).
//
// That is a declared simplification of CR 800.4j, which says the turn
// "continues to its completion without an active player" (ADR 0059
// Decision 6, owner decision 2026-09-17). The steps that turn had left
// do not happen, so the other players' "at the beginning of each end
// step" triggers skip that one turn, and delayed triggers scheduled
// for its end step wait for the next player's. The discard to hand
// size is skipped too; the player it belonged to has left. Their
// objects are already gone by the time this runs — CR 800.4a is
// performed inside leaveGameLocked, not here (#769, leave_game.go).
//
// When the departure comes from an SBA pass, all repeated checks have
// destroyed what they had to before this runs. Those deaths are counted
// in the ended turn's TurnTally, which the new turn then resets, and
// their dies triggers wait on PendingTriggers and go on the stack in
// the next player's upkeep. That is part of the same simplification:
// under CR 800.4j they would go on the stack in the turn that is still
// running.
//
// See the file comment for why this never runs inside a resolution.
// Caller must hold g.mu.
func (g *Game) advancePastEliminatedLocked() {
	numSeats := len(g.Seats)
	if numSeats == 0 {
		return
	}
	// ADR 0188 Decision 12: while the turn change waits on its question,
	// the old turn is already over and the next has not begun. Running
	// the seam again would end a turn twice. The pending answer chooses
	// the turn — unless the question has gone with its chooser (CR
	// 800.4k), in which case the departure is what moves play on: the
	// resume runs with the recommended answer's outcome, and the
	// departed player's extra turn is dropped as it would begin.
	if g.TurnChangePending {
		if !g.turnSkipOrderOpenLocked() {
			g.resumeTurnChangeLocked()
		}
		return
	}
	active := g.Turn.ActiveSeat
	if active < 0 || active >= numSeats || !g.Seats[active].Eliminated {
		ph := g.Turn.PriorityHolder
		if ph >= 0 && ph < numSeats && g.Seats[ph].Eliminated {
			g.grantPriorityLocked(active)
		}
		return
	}
	g.clearCombatLocked()
	g.sweepTurnEndLocked()
	if g.beginNextTurnLocked() {
		return
	}
	g.runStepEntryHooksLocked()
}

// clearGraveyardArrivalsLocked forgets Card.PutInGraveyardThisTurn in
// every graveyard as a turn begins. PutInGraveyardFrom stays: it is where
// the card came from, a fact that does not expire, and only the "this
// turn" half is time-bound. Caller must hold g.mu.
func (g *Game) clearGraveyardArrivalsLocked() {
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for i := range p.Graveyard.Cards {
			p.Graveyard.Cards[i].PutInGraveyardThisTurn = false
		}
	}
}
