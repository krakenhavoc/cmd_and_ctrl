package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// own_declare_idle.go is #7991 (the owner's decision of 2026-12-24): in the
// seat's own declare attackers step with nothing attacking and the stack
// empty, a cast or an activation with no verdict of its own answers
// nothing (answers_now false). With no attackers the declare blockers and
// combat damage steps are skipped (CR 508.8), so nothing can happen in
// this combat that the seat's postcombat main phase, which comes next,
// does not also offer. A move the window matches keeps its verdict.
//
// It is #7816's shape (own_combat_value.go) for every class, in this one
// step: the browser's rule 8 then reads "nothing to play" at the ticked
// step, which is what mcpseat.smartPassApplies already concludes there,
// so the two agree.

// ownDeclareIdle reports whether the seat is in its own declare attackers
// step (whoever makes its decisions, CR 723.1) with no creature attacking
// and nothing on the stack, a main phase still to come (Fatespinner can
// skip it), and no floating mana it would lose first (CR 106.4).
func ownDeclareIdle(g *game.Game, seat uuid.UUID) bool {
	if !isActiveSeat(g, seat) || g.Turn.Step != game.StepDeclareAttackers || len(stackEntries(g)) > 0 {
		return false
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].AttackingTarget != uuid.Nil {
			return false
		}
	}
	p := playerByID(g, seat)
	return p != nil && len(p.ManaPool) == 0 && g.MainPhaseAheadThisTurnForEffect()
}

// ownDeclareIdleVerdict is v, or false for a move with no verdict where
// ownDeclareIdle holds.
func (w *answerWindow) ownDeclareIdleVerdict(v *bool) *bool {
	if v != nil || !w.ownDeclareIdle {
		return v
	}
	no := false
	return &no
}
