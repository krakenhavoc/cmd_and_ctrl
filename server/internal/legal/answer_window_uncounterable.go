package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_uncounterable.go is #7787 (ADR 0009's amendment of
// 2026-12-27): a counter whose every target can't be countered answers
// nothing, so it does not hold smart auto-pass.
//
// A counterspell declares `remove`, which keeps no verdict (Q1), so the
// client read its targets_stack as a response wherever it had a target.
// Counterspell, Dispel and Force of Negation stopped their holders under
// Supreme Verdict, Void Rend and Niv-Mizzet, Parun, each "can't be
// countered": the counter resolves and does nothing (CR 101.2, "can't"
// wins). The engine's one gate is SpellCantBeCounteredForEffect and
// AbilityCantBeCounteredForEffect, the same the stack view's
// cant_be_countered chip reads (#1553, #2014), so a spell covered by a
// mana rider, a mark or a permanent reads the same. The heuristic already
// declines those casts (#7027, uncounterable.go).
//
// The gate is read for the window the seat is in. If the spell stops being
// uncounterable (an opponent destroys the Prowling Serpopard that covered
// it), what did that was on the stack above it, so the seat gets priority
// again before the spell resolves (CR 117.4), and the counter has no
// verdict then.
//
// The fact is declared on the card (TargetPurpose.Counters), not read from
// its text (#7519). A move keeps its verdict when any of these holds:
//
//   - a target can be countered (and no counter of the seat's is on its
//     way to it, #7805), or isn't on the stack;
//   - a clause doesn't declare Counters: Unsubstantiate returns its pick
//     and Mindbreak Trap exiles it, which still does something;
//   - the announcement answers anything besides remove and value;
//   - it is modal;
//   - its payment gives up a permanent an opponent's item targets, or any
//     permanent where a sacrifice outlet matches otherwise (Familiar's
//     Ruse returning a creature under Supreme Verdict): the payment itself
//     can save or deny it;
//   - another rule already gave it a verdict.
//
// An activated counter (Glen Elendra Archmage, Disruptive Student) is read
// the same way, with its other costs beside the permanents it gives up
// (counterActivationVerdict, answer_window_counter_activation.go).
//
// A missed response costs the player more than an extra stop.

// counterVerdict is v, or false for a move with no verdict that only
// counters, at targets on the stack that can't be countered (#7787) or that
// a counter of the seat's already targets (#7805, ownCounterAims).
// answers is what the announcement declares and gaveUp the permanents its
// payment sacrifices, exiles, returns or shrinks.
func (w *answerWindow) counterVerdict(g *game.Game, seat uuid.UUID, targets []game.TargetRef, purposes *game.TargetPurposes, answers game.Answers, modal bool, v *bool, gaveUp ...[]uuid.UUID) *bool {
	if v != nil || modal || len(targets) == 0 || answers&^(game.AnswerRemove|game.AnswerValue) != 0 {
		return v
	}
	for _, r := range targets {
		if r.Kind != game.TargetCard || !slotCounters(purposes, r.Slot) || !(stackItemCantBeCountered(g, r.ID) || ownCounterAims(g, seat, r.ID)) {
			return v
		}
	}
	if w.paymentAnswers(g, gaveUp...) {
		return v
	}
	no := false
	return &no
}

// slotCounters reports whether target slot `slot` is declared to only
// counter its pick (TargetPurpose.Counters).
func slotCounters(purposes *game.TargetPurposes, slot int) bool {
	for _, t := range purposes.List() {
		if t.Slot == slot && t.Counters {
			return true
		}
	}
	return false
}

// stackItemCantBeCountered reports whether id is a spell or an ability on
// the stack that can't be countered.
func stackItemCantBeCountered(g *game.Game, id uuid.UUID) bool {
	return g.SpellCantBeCounteredForEffect(id) || g.AbilityCantBeCounteredForEffect(id)
}

// paymentAnswers reports whether giving up these permanents could itself
// answer the window: one an opponent's item targets, or any permanent
// where a sacrifice outlet matches through more than such targets (a sweep,
// an edict, a combat; ADR 0142's owner answer 4), or under a targeted item
// that also hits what it doesn't target (Star of Extinction, sacBeyond).
// Not only a creature: Deprive returns a land an Armageddon would destroy.
func (w *answerWindow) paymentAnswers(g *game.Game, gaveUp ...[]uuid.UUID) bool {
	wide := w.sacBeyond || (w.matched.Has(game.AnswerSacOutlet) && !w.sacOnlyTargets)
	for _, ids := range gaveUp {
		for _, id := range ids {
			if battlefieldCardByID(g, id) != nil && (wide || w.targetedByOpp[id]) {
				return true
			}
		}
	}
	return false
}
