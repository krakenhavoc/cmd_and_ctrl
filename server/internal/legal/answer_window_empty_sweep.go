package legal

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_empty_sweep.go is #7842 (ADR 0009's amendment of
// 2026-12-24): a sweep whose class holds no permanent removes nothing,
// so it does not hold smart auto-pass.
//
// Aetherize ("Return all attacking creatures to their owner's hand")
// declares `remove` with Sweep{attacking_creatures, bounce}. `remove`
// keeps no verdict (Q1), so the client counted the cast as a response
// wherever it was castable: pass37's audit saw it hold 205 stops on
// opponents' turns with no creature attacking, under their token and
// scry triggers and at their end step, where it resolves and does
// nothing (CR 506.4: a creature is attacking only from its declaration
// until combat ends).
//
// So a cast whose card declares only remove and value, no modes and no
// targets, and a sweep with a named class that no permanent on the
// battlefield matches (sweepMatchesCard, anyone's), carries answers_now
// false, as #7787 makes a counter at a spell that can't be countered
// false. Sweep.Matches is an upper bound (Sweep.Partial), so an empty
// class is certain, and an unnamed or unknown class matches everything.
// What the spell does is read when it resolves, so the class is the one
// it would sweep if cast now; once a creature attacks, Aetherize has no
// verdict again, as before.
//
// Every other move keeps its verdict: a move another rule already gave
// one (#7048's over-size hand at the seat's own end step, #6523's
// own-trigger clauses), a card that declares any other answer (a sweep
// that also makes a blocker can still answer that way), a modal card, a
// cast with a target, an activation, and a sweep whose class holds a
// permanent.

// emptySweepVerdict is the move's AnswersNow once #7842 is applied:
// false for a cast with no verdict that only sweeps a class nothing on
// the battlefield is in; m.AnswersNow otherwise.
func (e *enumerator) emptySweepVerdict(m *Move) *bool {
	if m.Kind != KindCast || m.TargetsStack || m.AnswersNow != nil {
		return m.AnswersNow
	}
	card := cardAnywhere(e.g, m.Source)
	if card == nil || !(card.IsInstant() || card.IsSorcery()) {
		return m.AnswersNow
	}
	p := game.CardPurposeOfPtr(card)
	if p.Sweep.IsZero() || p.Sweep.Matches == "" || p.Answers&^(game.AnswerRemove|game.AnswerValue) != 0 {
		return m.AnswersNow
	}
	if game.ModeSpecFor(game.CatalogKey(*card)) != nil || castHasTargets(m) {
		return m.AnswersNow
	}
	if e.g.Battlefield != nil {
		for i := range e.g.Battlefield.Cards {
			if sweepMatchesCard(&e.g.Battlefield.Cards[i], p.Sweep.Matches) {
				return m.AnswersNow
			}
		}
	}
	no := false
	return &no
}

// castHasTargets reports whether a cast move names a target, or its
// params can't be read.
func castHasTargets(m *Move) bool {
	var p struct {
		Targets []targetWire `json:"targets"`
	}
	if len(m.Params) == 0 {
		return false
	}
	if json.Unmarshal(m.Params, &p) != nil {
		return true
	}
	return len(p.Targets) > 0
}
