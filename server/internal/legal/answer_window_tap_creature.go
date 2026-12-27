package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_tap_creature.go is #8258. The owner's decision of
// 2026-12-27: "'Tap target creature' stops smart auto-pass only around
// combat: before attacks on an opponent's turn, and before blocks on
// yours."
//
// A row that only taps a creature (Purpose.TapsCreature: Ballynock
// Trapper, Drowner of Hope) declared nothing, so it carried no verdict and
// stopped the seat under every opponent's item, in their declare steps and
// at their end step. Tapping keeps a creature from being declared as an
// attacker or a blocker, since both must be untapped (CR 508.1a, 509.1a),
// and does nothing to one already declared. Each half of the decision has
// one last window:
//
//   - an opponent's beginning of combat, the last priority before
//     attackers are declared (CR 507.2), as #7164 reads it, for a target
//     that could still be declared as an attacker;
//   - the seat's own declare attackers step once attackers are declared,
//     the last priority before blocks (CR 508.2), for a target that could
//     still be declared as a blocker of one of them. Before attackers are
//     declared nobody knows which creatures could block.
//
// Everywhere else the move is false. At the seat's own beginning of combat
// with no opponent's item on the stack it keeps no verdict, as an animate
// or combat_grant move does (the owner's decision of 2026-10-31): that is
// no stop at the default settings, and a player who ticks the step to tap
// a blocker before attacking still stops there.
//
// Under an opponent's item that threatens nothing of the seat's the combat
// waits for the empty stack (combatWaits, #7852 and #7924), which always
// follows in the same step, and under the seat's own trigger too
// (ownTopHold). An item that threatens the seat keeps the match: a Murder
// at the tapper would take the tap with it.

// tapCreatureVerdict is v for a row that doesn't declare TapsCreature, and
// otherwise whether tapping one of its targets now keeps it out of a
// combat. v is ownTriggerVerdict's, and is kept in the two cases that hold
// whatever a row declares: the seat's own trigger on top copies the
// activation (Ulalek, #6999), and the row sacrifices its own threatened
// creature (owner answer 4 of ADR 0142; self is selfSacrificed's).
func (e *enumerator) tapCreatureVerdict(p game.Purpose, targets []game.TargetRef, self *game.Card, v *bool) *bool {
	if !p.TapsCreature {
		return v
	}
	w := e.answerWindow()
	if w.ownTopCopiesAbilities || w.selfSacrificeMatches(self) {
		return v
	}
	if w.ownBeginCombat {
		return nil
	}
	now := false
	if !w.combatWaits {
		for _, r := range targets {
			if r.Kind == game.TargetCard && e.tapStopsDeclaration(r.ID) {
				now = true
				break
			}
		}
	}
	return w.ownTopHold(&now)
}

// tapStopsDeclaration reports whether tapping the creature now keeps it
// from being declared as an attacker (an opponent's beginning of combat)
// or as a blocker of one of the seat's attackers (the seat's own declare
// attackers step). It asks the engine's own eligibility tests, so a tapped,
// summoning-sick or defending creature, and a blocker no attacker of the
// seat's can be blocked by, are no reason to stop.
func (e *enumerator) tapStopsDeclaration(id uuid.UUID) bool {
	g, w := e.g, e.answerWindow()
	c := battlefieldCardByID(g, id)
	if c == nil {
		return false
	}
	switch {
	case g.Turn.Step == game.StepBeginCombat && !w.active:
		return isActiveSeat(g, c.Controller) && game.AttackerEligible(c, c.Controller)
	case g.Turn.Step == game.StepDeclareAttackers && w.active:
		if !game.BlockerEligible(c, c.Controller) {
			return false
		}
		for attacker := range w.ownAttackers {
			if g.CanBlockByEffectForEffect(id, attacker) {
				return true
			}
		}
	}
	return false
}
