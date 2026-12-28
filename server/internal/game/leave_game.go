package game

import (
	"slices"

	"github.com/google/uuid"
)

// leave_game.go is CR 800.4a: what happens to a departed player's
// OBJECTS when they concede or lose. The rest of the departure — the
// seat flag, the stack cleanup, the game-over check and the turn
// rotation — lives in mutations.go and rotation.go; this file is only
// the part the rule spells out object by object.
//
// The rule, in its order (CR 800.4a, Aug 7 2026):
//
//  1. every object the departing player OWNS leaves the game;
//  2. effects that gave that player control of anything END;
//  3. non-card objects they controlled on the stack cease to exist;
//  4. anything STILL controlled by them — another player's permanent
//     they had taken by an effect that did not end at step 2 — is
//     exiled.
//
// It is explicitly NOT a state-based action: it happens the moment the
// player leaves, not at the next priority boundary. So it runs inside
// leaveGameLocked, which is the one door both Concede and the SBA loss
// loop go through.
//
// Step 3 is older than this file (`cleanupStackForEliminatedLocked`,
// S13.1) and stays where it is; leaveGameObjectsLocked runs after it,
// which is also what folds the spell CARDS that step used to exile
// into step 1's removal — a card owned by the player who left leaves
// the game, it does not sit in exile.
//
// ADR 0060 has the decisions: why removal is a real removal rather
// than a "left the game" bucket, why nothing here fires a leaves-the-
// battlefield or dies trigger, and what happens to their commander.

// survivingSeatsLocked counts the seats still in the game. Caller must
// hold g.mu.
func (g *Game) survivingSeatsLocked() int {
	n := 0
	for _, s := range g.Seats {
		if !s.Eliminated {
			n++
		}
	}
	return n
}

// leaveGameObjectsLocked performs steps 1, 2 and 4 of CR 800.4a for
// the player who has just left, in that order — the order matters,
// and is the difference between a Mind Control that leaves with its
// controller (the creature goes back to its owner) and one that does
// not (the creature would be exiled).
//
// Caller must hold g.mu, and must already have set p.Eliminated.
func (g *Game) leaveGameObjectsLocked(playerID uuid.UUID) {
	// Their face-down cards were revealed by leaveGameLocked (CR
	// 702.143f, CR 708.9), before step 1 takes them out of the game.
	// CR 702.106e (ADR 0227): and their face-down conspiracies.
	g.revealHiddenAgendasLocked(playerID, "hidden agenda revealed as its owner leaves the game")

	// CR 901.6 (ADR 0216 §8): a departing planar controller hands the
	// designation on FIRST, which re-stamps every planar card's owner
	// (CR 901.15b), so step 1 below finds none of them theirs and the
	// communal planar deck is never swept.
	g.handOnPlanarControllerLocked(playerID)

	// 1. Everything they own leaves the game.
	removed := g.removeObjectsOwnedByLocked(playerID)

	// 2. Their control effects end. Every control-changing effect the
	//    engine has is a layer-2 continuous effect sourced from a
	//    permanent (ADR 0012 / the S24 Mind Control work), so step 1
	//    has already taken the SOURCE away and all that is owed is a
	//    recompute: `printedCharacteristic` seeds layer 2 from
	//    `BaseController`, so the creature goes back to whoever
	//    controlled it when it entered. The bump is by hand because
	//    nothing emitted an event for the removal above — deliberately,
	//    see removeObjectsOwnedByLocked — and the recompute is
	//    unconditional because step 4 reads Card.Controller off the
	//    back of it.
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()

	// 4. Anything still under their control belongs to somebody else
	//    and has nobody to control it. Exiled.
	g.exileStillControlledLocked(playerID)

	// CR 800.4b/d, and the same reasoning cleanupStackForEliminatedLocked
	// gives for PendingTriggers: nothing goes on the stack under the
	// control of a player who is not in the game. A delayed trigger
	// they scheduled has no controller to put it on the stack for, and
	// the elimination event itself may have harvested a trigger of
	// theirs a moment ago. An "until" return of theirs is kept (#1729,
	// CR 610.3): it is a one-shot effect, not a trigger, and the
	// departure may be what ends it. It runs at the next flush, after
	// the sweep above has taken their own cards out of exile, so a card
	// they owned is not put onto the battlefield on its way out.
	g.dropDelayedTriggersForLocked(playerID)
	g.dropPendingTriggersForLocked(playerID)

	// #994 / CR 800.4a: a prompt that OFFERS this seat is offering
	// somebody who is no longer a player. Ahead of the `removed` guard
	// below, and not under it, because this one is not about objects:
	// a player with nothing left on the board is still a player who has
	// left, and a "choose a player" prompt at another seat still has to
	// stop naming them. The prompts this seat itself owed were settled
	// one step earlier, by dropChoicesForPlayerLocked.
	g.pruneDepartedSeatOptionsLocked()
	// ADR 0227: a deal that waited on this seat's hidden agenda goes on
	// without it.
	g.dealIfAgendasChosenLocked()
	// #9502: a combat damage prompt can name a blocker, an attacker or an
	// attacked player that has just gone. Ahead of the guard too: a player
	// who owned nothing can still be the one attacked, or have controlled
	// a creature step 4 exiled.
	g.settleDepartedDamageChoicesLocked()
	// And every other prompt that lists what has gone and that the prunes
	// below don't cover (departed_prompts.go).
	g.settleDepartedPromptsLocked(removed)

	if len(removed) == 0 {
		return
	}
	// Two more prompt families can be left asking about objects that
	// are no longer there. Both are the same re-checks
	// executeBattlefieldLeaveLocked runs after any other permanent
	// leaves the battlefield, for the same reason: a queued choice
	// stops priority from passing, so the state-check loop is exactly
	// what does NOT run while one is open.
	g.pruneSacrificeChoicesLocked()
	// #1045: removeObjectsOwnedByLocked takes the departed player's
	// cards out of every zone directly — no zone move, so the exit
	// prune never sees them — and a survivor's choose-cards prompt can
	// have been naming them (Thoughtseize's pick at the hand that has
	// just left). reassignChoiceLocked prunes the prompts that CHANGE
	// HANDS; this is the rest of them.
	//
	// #9497: a revealed-hand pick keeps its candidates in a list of its
	// own, and so does the legend rule's prompt over permanents the
	// departed player owned. The same sweep covers them.
	g.pruneCardSetChoicesLocked()
	g.pruneStaleZoneChangeChoicesLocked()
}

// beginLeavingTogetherLocked records that these players leave the game at
// the same time: every player the same state-based-action check found to
// have lost (CR 704.3), and the teammates who go with each of them (CR
// 809.5b, 810.8a). The departures are carried out one seat at a time, and
// a designation one of them hands on (CR 725.4, 726.4, 901.6) must not
// stop at the next seat that is about to go. It returns the function that
// ends the record; inside a departure already recorded, both do nothing.
//
// Caller must hold g.mu (write).
func (g *Game) beginLeavingTogetherLocked(players ...*Player) func() {
	if g.leavingTogether != nil || len(players) == 0 {
		return func() {}
	}
	for _, p := range players {
		g.leavingTogether = append(g.leavingTogether, p.ID)
		if g.sharedTeamLocked() || g.IsEmperorLocked(p) {
			for _, q := range g.TeammatesLocked(p) {
				g.leavingTogether = append(g.leavingTogether, q.ID)
			}
		}
	}
	return func() { g.leavingTogether = nil }
}

// staysInGameLocked reports whether p is in the game and is not leaving it
// in the departure under way: a player a departing one can hand a
// designation to.
//
// Caller must hold g.mu.
func (g *Game) staysInGameLocked(p *Player) bool {
	return p != nil && !p.Eliminated && !slices.Contains(g.leavingTogether, p.ID)
}

// handOnPlanarControllerLocked is CR 901.6's departure rule: "if the
// current planar controller would leave the game, instead the next player
// in turn order that wouldn't leave the game becomes the planar
// controller, then the old planar controller leaves the game." Seats that
// are leaving at the same time are passed over (staysInGameLocked). With nobody left the designation stays, and the game is
// over anyway.
//
// Caller must hold g.mu (write).
func (g *Game) handOnPlanarControllerLocked(leaving uuid.UUID) {
	if g.Planechase == nil || g.Planechase.Controller != leaving {
		return
	}
	from := -1
	for i, p := range g.Seats {
		if p != nil && p.ID == leaving {
			from = i
			break
		}
	}
	n := len(g.Seats)
	if from < 0 {
		return
	}
	for k := 1; k < n; k++ {
		if p := g.Seats[g.SeatInTurnOrderForEffect(from, k)]; g.staysInGameLocked(p) {
			g.setPlanarControllerLocked(p.ID)
			return
		}
	}
}

// removeObjectsOwnedByLocked drops every card owned by the departed
// player out of every zone the game tracks, and reports how many went.
//
// It removes them from the zone slices directly instead of routing
// them through MoveCard, and that is the whole point: leaving the game
// is not a zone change. No EventZoneMove, no EventLTB, no EventETB, so
// no dies trigger, no leaves-the-battlefield trigger, and no CR 603.10
// last-known-information snapshot for an event that never happened.
// The departing player's Blood Artist does not see their own board go.
//
// Every zone, not just the departed player's own four: a card they own
// can be on the shared battlefield under another player's control
// (stolen), in shared exile, on the stack, and — through a sandbox
// move or an effect that puts a card into another player's zone — in
// somebody else's hand or graveyard. Ownership is the test the rule
// names, so ownership is the test here.
//
// Caller must hold g.mu.
func (g *Game) removeObjectsOwnedByLocked(playerID uuid.UUID) map[uuid.UUID]bool {
	removed := map[uuid.UUID]bool{}
	sweep := func(z *Zone) {
		if z == nil || len(z.Cards) == 0 {
			return
		}
		kept := make([]Card, 0, len(z.Cards))
		for _, c := range z.Cards {
			if c.Owner == playerID {
				removed[c.InstanceID] = true
				g.forgetObjectLocked(c.InstanceID)
				continue
			}
			kept = append(kept, c)
		}
		if len(kept) == len(z.Cards) {
			return
		}
		if len(kept) == 0 {
			z.Cards = nil
			return
		}
		z.Cards = kept
	}
	sweep(g.Battlefield)
	sweep(g.Stack)
	sweep(g.Exile)
	// #1199 / CR 702.26k: "Phased-out permanents owned by a player who
	// leaves the game also leave the game. This doesn't cause
	// zone-change abilities to trigger." Which is this function's own
	// contract exactly, so the holding slice joins the sweep rather
	// than needing a rule of its own. Without it a phased-out
	// permanent would be the one object in the game that survived its
	// owner — and would phase back in during a seat's untap step with
	// nobody controlling it.
	sweep(g.PhasedOut)
	for _, p := range g.Seats {
		sweep(p.Library)
		sweep(p.Hand)
		sweep(p.Graveyard)
		sweep(p.Command)
		// #623 / CR 114: emblems are owned objects in the command
		// zone, so they leave with their owner like everything else.
		// This is the ONLY thing in the game that removes one.
		sweep(p.Emblems)
		// ADR 0172: a companion still outside the game goes with its
		// owner too.
		sweep(p.Companion)
		// ADR 0191: and so does its sideboard.
		sweep(p.Sideboard)
		// ADR 0207: and its Attraction deck and junkyard.
		sweep(p.AttractionDeck)
		sweep(p.Junkyard)
		// And its Contraption deck and scrapheap (contraptions.go).
		sweep(p.ContraptionDeck)
		sweep(p.Scrapheap)
		// ADR 0231: and an archenemy's scheme deck (its face-up schemes
		// went with Emblems above).
		sweep(p.SchemeDeck)
	}
	if len(removed) > 0 {
		g.recomputeSplitSecondLocked()
	}
	return removed
}

// forgetObjectLocked drops the per-object bookkeeping that outlives a
// card's zone — the maps keyed by instance ID. An ordinary zone change
// keeps all of it (a bounced planeswalker that comes back this turn
// has still activated a loyalty ability this turn); an object leaving
// the game keeps none of it, because there is no object left to
// remember anything about.
//
// Caller must hold g.mu.
func (g *Game) forgetObjectLocked(cardID uuid.UUID) {
	if g.StackMeta != nil {
		delete(g.StackMeta, cardID)
	}
	if g.LoyaltyActivatedThisTurn != nil {
		delete(g.LoyaltyActivatedThisTurn, cardID)
	}
	delete(g.LoyaltyActivatedTwiceThisTurn, cardID)
	delete(g.LoyaltyPermanentTwiceThisTurn, cardID)
	delete(g.LoyaltyPermanentExtraThisTurn, cardID)
	delete(g.LoyaltyPermanentExtraUsedThisTurn, cardID)
	delete(g.LoyaltyExtraActivationsUsedThisTurn, cardID)
	if g.lastKnownBattlefield != nil {
		delete(g.lastKnownBattlefield, cardID)
	}
	if g.lastKnownTriggerIdentity != nil {
		delete(g.lastKnownTriggerIdentity, cardID)
	}
	if g.lastKnownCounters != nil {
		delete(g.lastKnownCounters, cardID)
	}
	g.forgetLastKnownPermanentLocked(cardID)
}

// exileStillControlledLocked is CR 800.4a's last clause: once the
// departed player's own objects are gone and their control effects
// have ended, anything on the battlefield that is STILL controlled by
// them is exiled.
//
// What reaches this today is a permanent whose control baseline IS the
// departed player without a continuous effect saying so — another
// player's card that entered the battlefield under the departed
// player's control (reanimated out of an opponent's graveyard, put
// onto the battlefield off the top of their library). A Mind Control
// does NOT reach it: the Aura left with its owner one step ago, so the
// recompute has already handed the creature back (CR 613.1b), which is
// the printed behaviour and the reason the two steps are ordered.
//
// This one IS a zone change, so it goes through the ordinary
// battlefield exit and its triggers fire — the creature really is
// exiled from the battlefield, and a survivor's "whenever a creature
// leaves the battlefield" watcher saw it happen.
//
// Caller must hold g.mu.
func (g *Game) exileStillControlledLocked(playerID uuid.UUID) {
	if g.Battlefield == nil {
		return
	}
	var stuck []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == playerID {
			stuck = append(stuck, c.InstanceID)
		}
	}
	for _, id := range stuck {
		if err := g.executeBattlefieldLeaveLocked(id, ZoneExile, uuid.Nil, nil, false, false, exileLink{}, exileCounterStamp{}, leaveMark{cause: LeaveCauseOther}); err != nil {
			g.EmitEvent(Event{
				Kind:     EventEffectError,
				ErrorMsg: "leaving the game: exile of a still-controlled permanent failed: " + err.Error(),
			})
		}
	}
}

// exileGhostControlledLocked is CR 800.4c: a control-changing effect
// ending hands its permanent back to the player who controlled it
// before, and THAT player may have left the game in the meantime. The
// permanent is exiled rather than handed to a ghost.
//
// It is the same outcome CR 800.4a gives a permanent still controlled
// by the player who has just left, one effect-ending later — the
// difference is only when the effect ends. The A-steals-it, B-departs,
// A's-effect-ends order is what reaches this and not
// exileStillControlledLocked: at the moment B left, A controlled the
// permanent, so there was nothing to exile.
//
// The rules perform this as part of the effect ending; the engine
// performs it on the next state-based-action pass, which is the first
// moment after an effect ends that anything looks at the whole board.
// Reports how many it exiled, so the SBA pass can count itself as
// having fired and run again.
//
// A game that has ENDED keeps its final board (ADR 0060 Decision 5)
// and no state check runs on it, so this never strips one.
//
// Caller must hold g.mu.
func (g *Game) exileGhostControlledLocked() int {
	if g.Battlefield == nil || g.State != StateActive {
		return 0
	}
	var ghosts []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		p := g.playerByIDLocked(c.Controller)
		if p == nil || !p.Eliminated {
			continue
		}
		ghosts = append(ghosts, c.InstanceID)
	}
	for _, id := range ghosts {
		if err := g.executeBattlefieldLeaveLocked(id, ZoneExile, uuid.Nil, nil, false, false, exileLink{}, exileCounterStamp{}, leaveMark{cause: LeaveCauseOther}); err != nil {
			g.EmitEvent(Event{
				Kind:     EventEffectError,
				ErrorMsg: "CR 800.4c: exile of a permanent left to a departed controller failed: " + err.Error(),
			})
		}
	}
	return len(ghosts)
}

// dropDelayedTriggersForLocked removes the departed player's delayed
// triggered abilities (CR 603.7) from the queue. See the CR 800.4b/d
// note at the call site.
//
// Caller must hold g.mu.
func (g *Game) dropDelayedTriggersForLocked(playerID uuid.UUID) {
	if len(g.DelayedTriggers) == 0 {
		return
	}
	kept := make([]*DelayedTrigger, 0, len(g.DelayedTriggers))
	for _, d := range g.DelayedTriggers {
		// #1729: an "until" return is not a triggered ability (CR
		// 610.3), so CR 800.4a/d do not take it with its controller.
		// It is what returns the card when their leaving is the very
		// event the "until" named — the crown handed on by CR 725.4,
		// their Hostage Taker leaving the battlefield with them.
		if d == nil || d.Controller != playerID || d.Until {
			kept = append(kept, d)
		}
	}
	g.DelayedTriggers = kept
	if len(g.DelayedTriggers) == 0 {
		g.DelayedTriggers = nil
	}
}

// dropPendingTriggersForLocked removes every triggered ability waiting
// in the APNAP queue whose controller has left the game. Extracted
// from cleanupStackForEliminatedLocked so the departure can re-run it
// after the elimination event and the CR 800.4a exiles have had their
// chance to harvest one more.
//
// Caller must hold g.mu.
func (g *Game) dropPendingTriggersForLocked(playerID uuid.UUID) {
	if len(g.PendingTriggers) == 0 {
		return
	}
	kept := g.PendingTriggers[:0]
	for _, t := range g.PendingTriggers {
		if t == nil || t.Controller != playerID {
			kept = append(kept, t)
		}
	}
	g.PendingTriggers = kept
}

// ---------------------------------------------------------------------
// CR 800.4g/h — a choice a departed player owed on somebody ELSE's
// object is reassigned, not dropped (#902).
// ---------------------------------------------------------------------
//
// The rules, verbatim (Aug 7 2026):
//
//	800.4f  If an object requires a player who has left the game to pay
//	        a cost or choose whether to pay a cost, that cost is not
//	        paid.
//	800.4g  If an object requires a player who has left the game to make
//	        a choice other than whether to pay a cost, the controller of
//	        the object chooses another player to make that choice. If the
//	        original choice was to be made by an opponent of the
//	        controller of the object, that player chooses another
//	        opponent if possible.
//	800.4h  If a rule requires a player who has left the game to make a
//	        choice, the next player in turn order makes that choice.
//
// Before #902 the engine dropped every prompt whose chooser had left
// (#864 / PR #868), which is right for their own material and wrong for
// a prompt a living player's card pointed at them. The drop is still
// the answer for most kinds and is still what happens when nobody is
// left to ask; what changes is that a prompt an object owes and a
// survivor can answer now changes hands.
//
// Three pieces, and no fourth:
//
//   - choiceDepartureDecisions — one row per PendingChoiceKind, the
//     table ADR 0060's amendment prints: is the prompt reassigned, and
//     when it is dropped instead, is there still something the drop has
//     to DO (#961, CR 800.4f)?
//   - choiceInheritorLocked — one inheritor policy: 800.4g's second
//     sentence, walked in turn order from the departed seat.
//     800.4h's "a rule requires" arm reassigns nothing today, because
//     every rule-required prompt the engine has is about the asked
//     player's own material and is never reassigned by the table.
//   - reassignDepartedChoiceLocked — the predicate the departure sweep
//     calls, which puts the two together and hands the winner to
//     reassignChoiceLocked (pending_choice.go) to perform.
//
// No kind is special-cased by card, and nothing here reads a card name.

// choiceDepartureRule is one row of the departure table: what becomes
// of a prompt of this kind when the seat that owes it leaves the game.
// Two columns, because the two questions are independent — a
// reassignment can still fail for want of an object or an inheritor,
// and the drop that follows is the same drop this row describes.
type choiceDepartureRule struct {
	// reassign — CR 800.4g: somebody else makes this choice.
	reassign bool
	// onDrop — what the DROP does, past forgetting the question.
	onDrop choiceDropAction
}

// choiceDropAction is the departure table's second column: the default
// action a dropped prompt of this kind still has to take, because the
// rule that stops it being asked says what happens instead (#961).
//
// The zero value is "nothing more to do", which is what a dropped
// prompt has always done. A kind with a real default action declares it
// HERE, in the table, so the departure sweep stays one loop over one
// table rather than growing a per-kind branch.
type choiceDropAction uint8

const (
	// dropDiscard — the question is simply forgotten. Every kind whose
	// material left with the player it was asked of.
	dropDiscard choiceDropAction = iota
	// dropDecline — CR 800.4f: "if an object requires a player who has
	// left the game to pay a cost or choose whether to pay a cost, that
	// cost is not paid". Not paying is an ANSWER, and the prompt's
	// "unless" branch is what happens when it is given — Rhystic Study
	// still draws, Smothering Tithe still makes its Treasure. The drop
	// runs the frame's decline continuation
	// (declineDepartedChoiceLocked, pending_choice.go).
	dropDecline
	// dropDefault — the question ends, and the REST OF THE CARD does
	// not. The drop runs the frame's continuation with the outcome the
	// kind reserves for "nobody chose" (option_pick's NoChoiceIndex,
	// defaultDroppedChoiceLocked in option_pick.go), which takes no
	// branch on the departed chooser's behalf and touches none of their
	// material.
	//
	// It is the #544 rule at the drop path (#1006): a continuation is
	// the rest of a card that is paused mid-resolution, and one that is
	// silently never called is a card that stops halfway — Fact or
	// Fiction putting neither pile anywhere, a Torment of Hailfire that
	// stops at the victim who left, a "choose a player" whose printed
	// sentence after the choice never runs. The two QUEUE-time paths
	// into the same kind were already careful about exactly this.
	dropDefault
	// dropSettle — the question ends and what it was holding up is
	// owed to the TABLE, not to any card: divide_shield (ADR 0108 §7)
	// holds an instance's damage events, some of them dealt to other
	// players. The drop divides the shield in the engine's order and
	// deals the damage, whoever left — there is no object gate, because
	// the damage is not the departed player's text to finish.
	dropSettle
)

// choiceDepartureDecisions classifies every PendingChoiceKind against
// CR 800.4f/g: does the choice still mean something when somebody else
// makes it — and if it does not, does the rule that ends it say what
// happens instead?
//
// DENY BY DEFAULT in both columns, and deliberately the opposite
// default from choiceGateDecisions (choice_gate.go). An unclassified
// kind is DROPPED and its drop does nothing, which is exactly the
// pre-#902 behaviour — safe, already shipped, and not a wedge. The
// failure mode of the wrong default here is a prompt that ends instead
// of moving, not a prompt handed to a seat it makes no sense for.
// TestEveryChoiceKindHasAReassignmentDecision fails until a new kind
// gets a row anyway.
//
// A `{}` row is that default spelled out: dropped, and the drop does
// nothing. `{reassign: true}` is only for kinds that can be about
// ANOTHER player's object. Everything else is one of three shapes:
//
//   - CR 800.4f — the choice is a cost, or whether to pay one. The
//     rule says the cost is simply not paid, so there is nobody to ask.
//     Not paying is still an ANSWER, though, and what it answers is in
//     the second column: pay_unless declares dropDecline (#961), and
//     option_pick declares dropDefault (#1006) for the other half of
//     the same idea — the question ends, the card does not.
//   - The material is the departed player's own, and CR 800.4a has
//     already taken it out of the game: their library, their hand,
//     their permanents, their mana pool, their loop.
//   - The prompt is welded to a pipeline that has its own terminal
//     outcome for a chooser who left — the CR 616 replacement pair,
//     whose drop settles the paused event through
//     finishDroppedReplacementLocked (#808).
var choiceDepartureDecisions = map[PendingChoiceKind]choiceDepartureRule{
	// --- CR 800.4g reassigns these -------------------------------
	//
	// pick_target: a triggered ability's CR 603.3d target pick. The
	// legal set is the whole board, and the trigger's source can be a
	// permanent a survivor controls.
	PendingChoicePickTarget: {reassign: true},
	// trigger_prompt: a CR 603.5 "you may" whose chooser was pointed
	// at somebody other than the source's controller
	// (TriggerOptionalPrompt.Chooser).
	PendingChoiceTriggerPrompt: {reassign: true},
	// choose_cards / discard_from_hand: Thoughtseize-shaped — the
	// chooser picks out of FromPlayer's pool, and when that is not
	// their own the question survives them.
	//
	// choose_cards declares dropDefault since #1027, for the reason
	// sacrifice does below: a DISCARD prompt is a choose_cards over
	// the discarding player's own hand, so it is never reassigned
	// (FromPlayer is the chooser), and since #1027 it can be one leg
	// of a RUN — "each opponent discards a card, then you draw a card
	// for each card discarded this way" — whose continuation has to
	// hear that the leg settled with nothing.
	//
	// Since #1225 the action IS a statement about the kind, and the
	// row is the plain one it looks like. A choose_cards that is no
	// run's leg still has no run to settle, but it does have the other
	// thing a paused resolution leaves behind — its keyed continuation,
	// the rest of the card (#4361 S7b) — and the drop runs it with nothing
	// picked, which is what the empty-candidate path at QUEUE time has
	// always done for the same closure. defaultDroppedChoiceLocked
	// still branches on the PROMPT rather than on the kind (#1027's
	// rule, three cases now instead of two), which is what keeps a
	// Thoughtseize pick that wanted nothing after it doing exactly
	// what it did before, and what lets the discard's run link win
	// over its own frame so a leg is never settled twice.
	PendingChoiceChooseCards:     {reassign: true, onDrop: dropDefault},
	PendingChoiceDiscardFromHand: {reassign: true},
	// #2115: the same pick with a variant. Its continuation is the rest
	// of the card ("if you don't, ..."), so a dropped one runs it with
	// nothing chosen (#9497), as an empty hand does when it is asked.
	PendingChoiceRevealedHandPick: {reassign: true, onDrop: dropDefault},
	// ADR 0166 §6: CR 800.4a ends the control when its controller
	// leaves, and the card leaves with a controlled player who does.
	// Either way the forced play is over.
	PendingChoiceControlledPlay: {},
	// #2947: the copies on offer are the chooser's, and CR 800.4a takes
	// them out of the game with them; the resolution goes on without
	// the casts.
	PendingChoiceResolutionCast: {},
	// option_pick: the second half of a pile split is a living
	// player's cards. Torment of Hailfire's "each opponent chooses"
	// is the same KIND and is still dropped — by the material test in
	// reassignDepartedChoiceLocked, not by this row.
	//
	// Its DROP is not the end of the effect, though, which is the
	// second column's whole point (#1006). An option pick is asked
	// from inside a resolution that is paused waiting for it, so the
	// drop runs the continuation with "nobody chose" and the rest of
	// the card finishes. That action asks a NARROWER question than
	// dropDecline's before it runs — see
	// departedChoiceActionAllowedLocked below.
	PendingChoiceOptionPick: {reassign: true, onDrop: dropDefault},
	// confirm is trigger_prompt's resolution-time twin — a CR 603.5
	// "you may" a card can address to any seat (Combustible Gearhulk
	// asks its target) — and it is reassigned for the same reason.
	// #902 dropped it because the prompt carried no record of whose
	// material it was about; ConfirmPrompt.FromPlayer (#961, the one
	// field that amendment's Consequences named) now carries it, so
	// gate 3 can tell a self-question from one asked across the table
	// and this row no longer has to be the safe answer. Every confirm
	// the engine queues today leaves FromPlayer defaulted to the
	// chooser, so every one of them is still dropped by the material
	// gate.
	//
	// The drop is dropDefault for option_pick's reason: a "each player
	// may" asked one seat at a time (Tempt with Discovery) hangs every
	// later player's question, and whatever comes after them, off this
	// answer. The continuation is told nobody accepted.
	PendingChoiceConfirm: {reassign: true, onDrop: dropDefault},
	// #1214, CR 608.2 (resolution_pick.go). Two of the three
	// resolution-time picks are about ANOTHER player's material by
	// construction, which is CR 800.4g's case and 800.4g's second
	// sentence besides: the choice was to be made by an opponent of
	// the object's controller, so another opponent makes it if there
	// is one (choiceInheritorLocked walks turn order from the departed
	// seat and is unchanged).
	//
	//   - reveal_pick — the cards are the CONTROLLER's, revealed off
	//     their library; an opponent says which of them they get.
	//     Gifts Ungiven does not stop being a spell because the
	//     opponent it named conceded.
	//   - their_permanents — the permanents belong to a seat that is
	//     not the chooser. CR 800.4a takes them out of the game only
	//     if that seat is the one who left, and the prompt's candidate
	//     prune (reassignChoiceLocked) already drops exactly those.
	//
	// Both declare dropDefault for the reason option_pick does (#1006):
	// each is one LEG of a RUN (the printed instruction in flight), and
	// a run whose continuation never hears that a leg was withdrawn is
	// a card that stops halfway. The action reaches settleRunLegLocked
	// through PendingChoice.promptRun, which is the branch
	// defaultDroppedChoiceLocked already takes on the run link rather
	// than on the kind (#1027) — so none of the three needed a case of
	// its own anywhere.
	PendingChoiceRevealPick:      {reassign: true, onDrop: dropDefault},
	PendingChoiceTheirPermanents: {reassign: true, onDrop: dropDefault},

	// --- CR 800.4f: a cost, or whether to pay one ----------------
	//
	// pay_unless is never reassigned — nobody else is asked to settle
	// a departed player's Rhystic tax — but the rule does not end
	// there: the cost is not paid, and "unless that player pays" is
	// exactly the branch that happens when it is not. The drop runs
	// the decline (#961).
	PendingChoicePayUnless: {onDrop: dropDecline},
	// pay_amount (ADR 0129 §3) is the same CR 800.4f cost, never
	// reassigned: nobody else pays a departed player's energy. The drop
	// runs the rest of the card with nothing paid, through the value
	// frame's "no choice" (dropDefault, chooseValueFrameOf), which is what
	// "the amount of {E} paid this way" is when none was.
	PendingChoicePayAmount: {onDrop: dropDefault},
	// entry_pay_life is 800.4f too, and its "unless" branch — the
	// permanent enters tapped — is about the departed player's OWN
	// permanent, which CR 800.4a takes out of the game in the same
	// breath. There is nothing for a drop action to do, so it keeps
	// the default rather than declaring one that could never fire.
	PendingChoiceEntryPayLife: {},
	// entry_reveal_from_hand (#1198) is entry_pay_life's row
	// verbatim and for its argument: the reveal is the "unless" of
	// the departed player's OWN entering permanent, which CR 800.4a
	// takes out of the game in the same breath, and the hand the
	// candidates live in went with it.
	//
	// The empty second column does NOT leave the paused entry
	// dangling: the frame rides PendingChoice.replacementResume, so
	// dropChoicesForPlayerLocked hands it to
	// finishDroppedReplacementLocked without a row of its own.
	// dropDefault would be wrong rather than merely unnecessary —
	// this kind's continuation is a replacement event, and settling
	// it once through the drop action and once through the frame is
	// the double-resume the second column exists to avoid.
	PendingChoiceEntryRevealFromHand: {},
	// entry_controller (ADR 0102) is dropped, never reassigned: the
	// chooser is the would-be controller of the entering permanent,
	// which is normally their own card and leaves the game with them
	// (CR 800.4a step 1). When it is not — a reanimation "under your
	// control" of another player's card — the effect putting it has
	// ceased to exist with its controller, and the entry is abandoned
	// with the card where it was. Like entry_reveal_from_hand, the
	// frame rides PendingChoice.replacementResume, so
	// finishDroppedReplacementLocked settles the paused entry with no
	// drop action of its own. An OFFERED seat leaving is the other
	// case, and pruneDepartedSeatOptionsLocked handles it.
	PendingChoiceEntryController: {},
	// entry_riot (ADR 0109 §10) is the departed player's OWN entering
	// permanent, which leaves the game with them (CR 800.4a), and its
	// frame rides replacementResume like entry_controller's.
	PendingChoiceEntryRiot: {},
	// entry_read_ahead (#2123) is entry_riot's row for entry_riot's
	// reason: the departed player's own entering Saga leaves the game
	// with them (CR 800.4a), and the frame rides replacementResume.
	PendingChoiceEntryReadAhead: {},
	// entry_attack_target (Kira Nerys, Firebrand) is entry_read_ahead's
	// row for its reason: the chooser is the entering creature's
	// would-be controller, whose own creature leaves the game with them
	// (CR 800.4a), and the frame rides replacementResume.
	PendingChoiceEntryAttackTarget: {},
	// ADR 0098's two siblings take the same row for the same reason:
	// the discard or the sacrifice is the "unless" of the departed
	// player's own entering permanent, and the hand or the permanents
	// it would have named went with them (CR 800.4a).
	PendingChoiceEntryDiscardFromHand: {},
	PendingChoiceEntrySacrifice:       {},
	// ADR 0170: the entering permanent is the departed player's own and
	// leaves the game with them (CR 800.4a); the frame rides
	// replacementResume like its three siblings'.
	PendingChoiceEntryChoosePermanents: {},
	// The ADR 0170 amendment 2026-11-30's exile pick takes the same row:
	// the entering permanent is the departed player's own.
	PendingChoiceEntryExileToGraveyard: {},
	// The ADR 0170 amendment 2026-12-01's graveyard exile and its
	// per-card counter question take the same row: the entering
	// permanent is the departed player's own.
	PendingChoiceEntryExileFromGraveyard: {},
	// S82 GAP12's graveyard-or-hand exile takes the same row.
	PendingChoiceEntryExileFromGraveyardOrHand: {},
	PendingChoiceEntryCounterKind:              {},
	// aura_host (CR 303.4f, #3158) is entry_controller's row for its
	// reason: the chooser is the would-be controller of the entering
	// Aura, normally their own card, which leaves the game with them
	// (CR 800.4a); when it is not, the effect putting it has ceased to
	// exist with its controller. The frame rides replacementResume, so
	// finishDroppedReplacementLocked abandons the entry and the Aura
	// stays where it was.
	PendingChoiceAuraHost: {},
	// turn_skip_order (ADR 0188 Decision 12) is never reassigned: the
	// question is about the departed player's own extra turn, which
	// doesn't begin now (CR 800.4k). The drop itself takes no action.
	// What the question was holding up is the turn change, and the
	// departure moves it on: advancePastEliminatedLocked, which every
	// departure reaches once it has settled, finds the flag set with no
	// question open and resumes, and the selection loop drops the turn
	// as it would begin. That is answer 0's outcome without spending a
	// charge nobody can owe any more. The resume waits for the departure
	// to finish instead of running inside it, which is why this is not
	// dropDefault.
	PendingChoiceTurnSkipOrder: {},
	// mana_pick is a cost's other half: the mana would enter a pool
	// that has left the game with its player.
	PendingChoiceMana: {},
	// #6101: mana_pick_for_player too — the chosen player's pool has
	// left with them. The activator's cost stays paid (CR 800.4a: there
	// is nobody left to ask).
	PendingChoiceManaForPlayer: {},

	// --- their own material, already gone (CR 800.4a) ------------
	//
	// sacrifice is never reassigned — nobody else picks which of a
	// departed player's permanents dies, and CR 800.4a has taken them
	// off the table anyway — but since #1019 the DROP is not always
	// the end of the instruction. A prompt is one leg of a RUN (one
	// printed "each player sacrifices a creature of their choice",
	// however many seats it asked), and a run whose continuation never
	// hears about a withdrawn leg is a card that stops halfway. The
	// drop settles that leg with "sacrificed nothing", which is
	// dropDefault's whole shape: it takes no branch on the departed
	// chooser's behalf and touches none of their material.
	//
	// Gated like every other dropDefault (choiceObjectSurvivesLocked),
	// so a run whose own source left with its controller is abandoned
	// rather than paid out — which is the right answer, because the
	// payout belonged to the seat that has gone.
	PendingChoiceSacrifice: {onDrop: dropDefault},
	// own_permanents is their_permanents' sibling with the one field
	// that decides this column the other way (#1214): the chooser IS
	// the permanents' controller, so the whole pool is material CR
	// 800.4a has taken out of the game in the same breath — Scapeshift
	// asking which of YOUR lands you sacrifice has nothing left to ask
	// once you are gone. Never reassigned; the drop still settles its
	// leg, for sacrifice's reason one row up.
	PendingChoiceOwnPermanents: {onDrop: dropDefault},
	// ADR 0107 §6. A choose_source is the shield's controller choosing
	// for their own shield, which CR 800.4a ends with them; nothing is
	// reassigned. The drop settles with no source, so the shield is
	// simply never made and the rest of the card finishes.
	PendingChoiceChooseSource: {onDrop: dropDefault},
	// ADR 0114 §4. A ring_bearer's candidates are the departing
	// player's own creatures, which CR 800.4a takes with them, so
	// nothing is reassigned. The drop runs the continuation with
	// nothing chosen: the tempt still completes (CR 701.54d) and no
	// frame is stranded. A trigger it would cause is controlled by the
	// player who left, so CR 800.4d keeps it off the stack.
	PendingChoiceRingBearer: {onDrop: dropDefault},
	// #2525. A proliferate is the proliferating player's own choice and
	// is never reassigned. The drop runs the continuation with nothing
	// chosen: no counters are given, a "proliferate twice" notices the
	// seat has gone and stops, and the rest of the card finishes.
	PendingChoiceProliferate: {onDrop: dropDefault},
	// ADR 0108 §7. A divide_shield is the protected player's, and the
	// shield was protecting them or their permanents, which CR 800.4a
	// takes with them: nothing is reassigned. But the instance's other
	// events are other players' damage, so the drop settles: the
	// engine's order, and everything is dealt.
	PendingChoiceDivideShield: {onDrop: dropSettle},
	PendingChoiceLegendRule:   {},
	// ADR 0115: the CR 903.9a question is the commander's OWNER's, and
	// CR 800.4a takes the owner's cards out of the game with them.
	PendingChoiceCommanderReturn: {},
	PendingChoiceScry:            {onDrop: dropDefault},
	PendingChoiceSurveil:         {onDrop: dropDefault},
	PendingChoiceLookAtTop:       {onDrop: dropDefault},

	// #5458: the graveyard being ordered is the departed player's own,
	// and leaves the game with them (CR 800.4a).
	PendingChoiceGraveyardOrder: {},

	// #5537: the redistribution is the caster's choice, and the spell is
	// theirs (CR 800.4a): with them gone nobody redistributes, and every
	// player keeps their own life total.
	PendingChoiceRedistributeLife: {},

	// ADR 0088. Most printed choosers own the pile, and CR 800.4a
	// takes it out of the game with them; the cards stay where the
	// effect left them. #1298 added three whose chooser does NOT own
	// the cards, and the drop is still right for each: Jace, the Mind
	// Sculptor's +2 and Portent leave the looked-at cards on top of
	// the other player's library, untouched (the looker's knowledge
	// leaves with them); Hinder's spell was never countered — the
	// choice comes before the counter, and a counter nobody finished
	// did not happen — so it stays on the stack; and a Temporal
	// Cleansing whose OWNER leaves took the permanent with them.
	PendingChoicePutInLibrary:  {},
	PendingChoiceSearchLibrary: {onDrop: dropDefault},
	// ADR 0198: the chooser's own collection, which CR 800.4a takes out
	// of the game with them. Nothing was minted, so nothing is left.
	PendingChoiceOutsideCollection: {},
	PendingChoiceMayCast:           {},
	PendingChoiceCopyTarget:        {},
	// creature_type: the stored as-enters form has no frame and is just
	// dropped; the resolution-time form (#2382) runs its continuation
	// with "" so Patriarch's Bidding's later seats are still asked.
	PendingChoiceCreatureType: {onDrop: dropDefault},
	PendingChoiceCardName:     {},
	PendingChoiceColor:        {onDrop: dropDefault},
	// S8-35: a word or an artist the departed chooser owed. Nothing was
	// minted; the as-enters form notes nothing and the resolution-time
	// form's effect goes with its controller.
	PendingChoiceWord: {},
	// The attacker whose damage is being assigned was theirs, and it
	// left with them.
	PendingChoiceDamageAssignment: {},
	// Their triggers are dropped outright (CR 800.4d,
	// dropPendingTriggersForLocked), so there is nothing left to order
	// and nothing left to pick a mode for. mode_pick (#764, CR 603.3c)
	// looks like pick_target's twin — an object's choice that is not a
	// cost — and is never reassigned for the rule one number
	// earlier: "if a
	// triggered ability that would be controlled by a player who has
	// left the game would be put onto the stack, it isn't put on the
	// stack". Choosing a mode for an ability that will never be
	// announced is choosing nothing.
	//
	// #5771: except an opponent's mode choice for a spell being cast,
	// which a spell requires and which reassignDepartedChoiceLocked
	// passes on (opponent_mode.go). The row stays a drop for every
	// trigger's mode_pick.
	PendingChoiceTriggerOrder: {},
	PendingChoiceModePick:     {},
	// CR 310.9's protector is chosen by the battle's controller as it
	// enters; the battle left with them.
	PendingChoiceChooseProtector: {},
	// The flip belongs to its flipper, who is named by the frame the
	// reassignment deliberately does not touch.
	// The drop settles as a flip that was never made, so the players
	// after them still flip (Goblin Assassin's "each player").
	PendingChoiceCoinCall: {onDrop: dropDefault},
	// CR 732: the allowance is on THEIR loop's tally key.
	PendingChoiceLoopShortcut: {},
	// ADR 0193: CR 732.2b asks each player still in the game, so a
	// departed seat's question is simply dropped. TendLoopRecording then
	// ends the recording: a player leaving changes the board the
	// proposal was made against.
	PendingChoiceLoopProposal: {},
	// untap_choice is CR 502.3's determination, and it is doubly
	// theirs: the permanents in question are the ones they control
	// (ADR 0070 Decision 4 scopes the caps and opt-outs to the active
	// player's own set), and CR 800.4a has taken those out of the
	// game with them. It is also CR 800.4h's shape rather than
	// 800.4g's — a rule asks it, not an object — and the next player
	// in turn order does not inherit it, because the step it pauses
	// is the departed player's own and their turn ends with them
	// (CR 800.4a, advancePastEliminatedLocked). Dropping it cannot
	// wedge the cursor: the departure sweep ends the turn and the
	// rotation re-enters the next seat's untap step, which makes its
	// own determination.
	PendingChoiceUntapChoice: {},
	// #1196, CR 115.7. retarget looks like pick_target's twin — the
	// legal set is the whole board, and the item being redirected can
	// be a survivor's spell — and is classified the OPPOSITE way, on
	// purpose. pick_target asks "which target does this ability of
	// yours take"; a retarget asks "where do YOU want this spell
	// pointed", and that is a decision belonging to the seat that
	// cast the Deflecting Swat. Nobody else inherits it: CR 800.4's
	// rule for a choice a departed player would have made is that the
	// choice is not made, and the printed outcome of a retarget that
	// is not made is that the targets are unchanged (CR 115.7a's
	// wording for the same situation). The drop does nothing beyond
	// forgetting the question because there is nothing else to do —
	// the item is still on the stack with the targets it had, and the
	// retargeting spell finished resolving before the prompt opened.
	PendingChoiceRetarget: {},

	// --- the CR 616 pair, which settles its own drop (#808) ------
	PendingChoiceReplacementOrder:    {},
	PendingChoiceOptionalReplacement: {},
}

// ReassignableChoiceKinds lists every kind choiceDepartureDecisions has
// a row for, so a test can hold that list against the kinds the gate
// classifies and fail on one that was never decided. Order is
// unspecified. Mirrors ClassifiedChoiceKinds (choice_gate.go).
func ReassignableChoiceKinds() []PendingChoiceKind {
	out := make([]PendingChoiceKind, 0, len(choiceDepartureDecisions))
	for kind := range choiceDepartureDecisions {
		out = append(out, kind)
	}
	return out
}

// reassignDepartedChoiceLocked is THE predicate behind "is this prompt
// reassigned or dropped", and the only place the question is answered.
// It reports whether `c` — a choice owed by a player who has just left
// — was handed to somebody else; false means the caller drops it the
// way it always did.
//
// Two gates, in this order:
//
//  1. The KIND. choiceDepartureDecisions above.
//  2. The OBJECT. CR 800.4g reassigns a choice an OBJECT requires, so
//     there has to still be one: the prompt's Source must be findable
//     and controlled by a player still in the game. A prompt whose
//     object left with its controller — which after CR 800.4a is every
//     prompt the departed player's own card asked — has nothing left to
//     require it.
//     CR 800.4h's "a rule requires" arm reassigns nothing today, and
//     that is a statement about the engine rather than about the rule:
//     every rule-required prompt it has (the legend rule, a cleanup
//     discard, a mulligan) is a choice about the asked player's own
//     permanents or hand, so none of them is reassigned above anyway.
//  3. The MATERIAL. A prompt about the departed player's OWN pool has
//     no answer that does anything: CR 800.4a took that pool out of the
//     game a moment ago, so every branch of Torment of Hailfire's "lose
//     3 life unless you sacrifice or discard" acts on a player who is
//     not there. FromPlayer is the engine's name for whose material a
//     prompt is about — protocol's redactChoiceCards reads the same
//     field for the same meaning — so FromPlayer == Chooser is the test.
//     An unset FromPlayer makes no claim about material and falls
//     through to the other two gates.
//
// Gates 2 and 3 are departedChoiceObjectLocked, which dropDecline
// (#961) also has to pass in full: CR 800.4f's "an OBJECT requires a
// player who has left the game to pay a cost" is 800.4g's opening
// clause, one rule earlier. dropDefault passes gate 2 only —
// departedChoiceActionAllowedLocked below says why.
//
// Caller must hold g.mu.
func (g *Game) reassignDepartedChoiceLocked(c *PendingChoice) bool {
	// #5771: an opponent's mode choice for a spell being cast is the
	// spell's, not a trigger's (the mode_pick row's reason for dropping
	// does not apply), so CR 800.4g passes it to another opponent.
	if c == nil || !(choiceDepartureDecisions[c.Kind].reassign || c.isOpponentModePick()) {
		return false
	}
	controller, ok := g.departedChoiceObjectLocked(c)
	if !ok {
		return false
	}
	to := g.choiceInheritorLocked(c, controller)
	if to == uuid.Nil {
		return false
	}
	return g.reassignChoiceLocked(c, to)
}

// departedChoiceObjectLocked is gates 2 and 3 above, and the answer to
// "is there still an object, in the game and somebody else's, that
// requires this prompt?". Returns that object's controller.
//
// Both callers need it and neither may skip it. A reassignment without
// gate 2 hands a prompt to a seat for an object nobody controls; a drop
// action without it runs a departed player's own card's consequence on
// material CR 800.4a has already taken — cumulative upkeep's "sacrifice
// this permanent unless you pay" would sacrifice a permanent that is
// leaving the game anyway, and the sacrifice is observable (it is a
// death, and other players' triggers watch for one).
//
// Caller must hold g.mu.
func (g *Game) departedChoiceObjectLocked(c *PendingChoice) (uuid.UUID, bool) {
	if c == nil || c.FromPlayer == c.Chooser {
		return uuid.Nil, false
	}
	return g.choiceObjectSurvivesLocked(c)
}

// choiceObjectSurvivesLocked is gate 2 on its own: is there still an
// object, in the game and somebody else's, whose text this prompt
// belongs to? Returns that object's controller.
//
// Split out of departedChoiceObjectLocked in #1006 because the two
// drop actions need different halves of it, and the difference is the
// difference between the two actions:
//
//   - dropDecline ACTS, and what it acts on is the departed player's
//     own material — cumulative upkeep's "sacrifice this permanent
//     unless you pay". So it needs gate 3 as well (FromPlayer is not
//     the chooser), or it sacrifices a permanent CR 800.4a has already
//     taken off the table, which is observable: a sacrifice is a death
//     and other players' triggers watch for one.
//   - dropDefault takes NO branch. It runs the continuation with
//     "nobody chose", which touches nothing the departed player owned
//     and decides nothing on their behalf. What it needs is only an
//     object whose text is unfinished — gate 2. Torment of Hailfire is
//     the case that makes the difference load-bearing: the prompt is
//     about the departing opponent's OWN permanents and hand (gate 3
//     fails), and the rest of the run is every LATER opponent's
//     question, which used to die with it.
//
// Caller must hold g.mu.
func (g *Game) choiceObjectSurvivesLocked(c *PendingChoice) (uuid.UUID, bool) {
	if c == nil {
		return uuid.Nil, false
	}
	controller := g.choiceObjectControllerLocked(c)
	if controller == uuid.Nil || controller == c.Chooser {
		return uuid.Nil, false
	}
	if p := g.playerByIDLocked(controller); p == nil || p.Eliminated {
		return uuid.Nil, false
	}
	return controller, true
}

// departedChoiceActionAllowedLocked is the precondition for running a
// dropped prompt's DROP ACTION after its chooser has left the game —
// the one place the per-action difference in gates is written down.
//
// It is asked by the departure sweep only. A prompt withdrawn for any
// other reason (dropChoiceLocked, pending_choice.go) has a chooser and
// an object still in the game by construction, so there is nothing to
// gate: only a departure can take the card the continuation belongs to
// out of the game underneath it.
//
// Caller must hold g.mu.
func (g *Game) departedChoiceActionAllowedLocked(c *PendingChoice) bool {
	if c == nil {
		return false
	}
	switch choiceDepartureDecisions[c.Kind].onDrop {
	case dropDecline:
		_, ok := g.departedChoiceObjectLocked(c)
		return ok
	case dropDefault:
		_, ok := g.choiceObjectSurvivesLocked(c)
		return ok
	case dropSettle:
		return true
	}
	return false
}

// choiceInheritorLocked is CR 800.4g's "who makes it instead", and the
// only inheritor policy in the tree. `controller` is the controller of
// the object that requires the choice, already checked to be a player
// still in the game. Returns uuid.Nil when nobody is left, which is the
// caller's signal to drop.
//
// ONE WALK, the seats in turn order starting after the seat that left:
//
//   - The FIRST surviving opponent of the controller wins. That is
//     CR 800.4g's second sentence — "if the original choice was to be
//     made by an opponent of the controller of the object, that player
//     chooses another opponent if possible" — and it is the sentence
//     that always fires, because a choice the controller themselves
//     owed cannot reach here: CR 800.4a would have taken the object out
//     of the game along with them.
//   - The controller is the "if possible" fallback, taken only when no
//     other opponent is left. That is the first sentence's plain
//     reading: the controller chooses another player, and the only
//     other player is themselves.
//
// The engine does not prompt the controller to NOMINATE somebody, which
// is what the rule literally describes. Turn order from the departed
// seat is the deterministic stand-in, for the reason every other
// "choose a player" default in this engine is APNAP: a table of four
// bots has to reach the same answer as a table of four humans, and an
// extra prompt to pick who answers a prompt is a second place the table
// can wedge.
//
// Caller must hold g.mu.
func (g *Game) choiceInheritorLocked(c *PendingChoice, controller uuid.UUID) uuid.UUID {
	if c == nil {
		return uuid.Nil
	}
	n := len(g.Seats)
	seat := -1
	for i, p := range g.Seats {
		if p != nil && p.ID == c.Chooser {
			seat = i
			break
		}
	}
	if seat < 0 {
		return uuid.Nil
	}
	fallback := uuid.Nil
	// An opponent's choice passes to another opponent, so never to a
	// teammate of the controller (CR 102.3).
	byOpponent := g.IsOpponent(controller, c.Chooser)
	for offset := 1; offset <= n; offset++ {
		p := g.Seats[g.SeatInTurnOrderForEffect(seat, offset)]
		if p == nil || p.Eliminated || p.ID == c.Chooser {
			continue
		}
		if byOpponent && g.AreTeammates(controller, p.ID) {
			continue
		}
		if p.ID == controller {
			if fallback == uuid.Nil {
				fallback = p.ID
			}
			continue
		}
		return p.ID
	}
	return fallback
}

// choiceObjectControllerLocked names the object that requires the
// choice — CR 800.4g's "the object" — or uuid.Nil when there isn't one
// the engine can still see, which is CR 800.4h's case.
//
// A prompt's Source is the card that asked. It is looked up across
// every zone rather than the battlefield alone, because a resolution-
// time prompt outlives its spell: the card is in its owner's graveyard
// by the time the question is answered (pending_choice.go's header).
// A card off the battlefield may carry no controller, so ownership is
// the fallback — for a spell the two are the same player in every case
// this reaches.
//
// Caller must hold g.mu.
func (g *Game) choiceObjectControllerLocked(c *PendingChoice) uuid.UUID {
	if c == nil || c.Source == uuid.Nil {
		return uuid.Nil
	}
	card := g.findCardByIDLocked(c.Source)
	if card == nil {
		return uuid.Nil
	}
	if card.Controller != uuid.Nil {
		return card.Controller
	}
	return card.Owner
}
