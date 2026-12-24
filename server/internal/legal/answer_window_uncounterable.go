package legal

import (
	"encoding/json"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_uncounterable.go is #7787 (ADR 0009's amendment of
// 2026-12-24): a counter whose every target can't be countered answers
// nothing, so it does not hold smart auto-pass.
//
// A counterspell declares `remove`, which keeps no verdict (Q1), so the
// client read its targets_stack as a response wherever it had a target.
// pass34's audit saw Counterspell, Dispel, Force of Negation and An Offer
// You Can't Refuse stop their holders under Supreme Verdict, Void Rend
// and Niv-Mizzet, Parun, each "can't be countered": the counter resolves
// and does nothing (CR 101.2, "can't" wins). The engine's one gate is
// SpellCantBeCounteredForEffect and AbilityCantBeCounteredForEffect, the
// same the stack view's cant_be_countered chip reads (#1553, #2014), so a
// spell marked by a mana rider or a shield reads the same. The heuristic
// already declines those casts (#7027, uncounterable.go).
//
// So a cast whose every target is a spell or ability on the stack that
// can't be countered, picked by a clause the card declares only counters
// it (TargetPurpose.Counters, effects.CountersTarget), carries
// answers_now false, whatever it declares, as #7467's ownStackOnlyVerdict
// does for a counter aimed only at the seat's own spell. What is left of
// such a cast is its riders (Arcane Denial's draws, Rewind's untap), which
// are value, and a value cast holds no stop under an opponent's item
// (#2877).
//
// Every other move keeps its verdict: a clause that doesn't declare
// Counters (Unsubstantiate returns its pick and Mindbreak Trap exiles it, which
// still does something to an uncounterable spell; and every counter not
// yet declared), a card that declares any answer besides remove and value
// (a counter that also amasses or makes a blocker can still answer the
// window that way), a move with any target that can be countered or isn't
// on the stack, a modal pick, and an activation. A missed response costs
// the player more than an extra stop.

// uncounterableVerdict is the move's AnswersNow once #7787 and #7805
// are applied: false for a cast that only counters, at targets that can't
// be countered or that a counter of the seat's already targets
// (ownCounterAims); m.AnswersNow otherwise.
func (e *enumerator) uncounterableVerdict(m *Move) *bool {
	if !m.TargetsStack || m.Kind != KindCast {
		return m.AnswersNow
	}
	if m.AnswersNow != nil && !*m.AnswersNow {
		return m.AnswersNow
	}
	var p struct {
		Targets []targetWire `json:"targets"`
	}
	if json.Unmarshal(m.Params, &p) != nil || len(p.Targets) == 0 {
		return m.AnswersNow
	}
	card := cardAnywhere(e.g, m.Source)
	if card == nil {
		return m.AnswersNow
	}
	own := game.CardPurposeOfPtr(card)
	if own.Answers&^(game.AnswerRemove|game.AnswerValue) != 0 {
		// A rider declared as an answer of its own (Saw It Coming's
		// cousins that amass, a counter that makes a blocker) can still
		// answer the window.
		return m.AnswersNow
	}
	purposes := own.Targets
	for _, t := range p.Targets {
		if t.Mode != 0 || !slotCounters(purposes, t.Slot) {
			return m.AnswersNow
		}
		id, err := uuid.Parse(t.ID)
		if err != nil || !(stackItemCantBeCountered(e.g, id) || e.ownCounterAims(id)) {
			return m.AnswersNow
		}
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
	item := g.StackMeta[id]
	if item == nil {
		return false
	}
	if item.Kind == game.StackItemSpell {
		return g.SpellCantBeCounteredForEffect(id)
	}
	return g.AbilityCantBeCounteredForEffect(id)
}
