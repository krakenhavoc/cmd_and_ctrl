package game

import (
	"slices"

	"github.com/google/uuid"
)

// autotap_sacrifice_last.go — #7371: the executor activates a plan's
// sources that sacrifice nothing before the ones whose cost sacrifices
// them.
//
// The planner reads every source's output off the board as it stands
// when the plan is made, and materializePlanInLocked re-reads a scaled
// output (S32, #352) as it activates each source in turn. A plan that
// counts an Eldrazi Spawn for Gaea's Cradle and also sacrifices the
// Spawn for its {C} is only true if the Cradle is tapped first: in the
// plan's own order (coloured requirements first, then generic) the
// Spawn went first, the Cradle made one {G} fewer and the cast came up
// short (Breaker of Creation, tapaudit16). CR 601.2g lets the payer
// activate mana abilities in any order, so the order is the payer's to
// pick, and this one keeps every count the planner read.
//
// A plan with a costed entry (a Signet, a filter land) keeps its order:
// a costed entry is funded by the mana of the entries before it
// (plannedTap.FundedBy), and moving one of those could leave it unfunded.
// So does every plan while a triggered mana ability is on the battlefield
// (Crypt Ghast's extra {B}, manaTriggersExistLocked): the planner models
// those triggers in the order it planned, clone-checks a plan that counts
// them and falls back to one that counts none (autotap_trigger_mana.go),
// and a reordered plan could make a trigger fire that plan did not expect.

// sacrificesLastLocked is `plan` with every entry whose planned ability
// sacrifices its source moved after the rest, each group in plan order.
// The same slice when nothing moves. Caller must hold g.mu.
func (g *Game) sacrificesLastLocked(controller uuid.UUID, plan tapPlan, spend ManaSpendContext) tapPlan {
	if len(plan) < 2 || g.manaTriggersExistLocked() {
		return plan
	}
	sacrifices := make([]bool, len(plan))
	any := false
	for i, planned := range plan {
		if planned.Costed || len(planned.FundedBy) > 0 {
			return plan
		}
		card, ok := g.battlefieldCardLocked(planned.CardID)
		if !ok || card == nil {
			continue
		}
		sp := spend
		if ab := g.plannedAbilityLocked(controller, *card, planned, &sp); ab != nil && ab.SacrificeCost {
			sacrifices[i] = true
			any = true
		}
	}
	if !any {
		return plan
	}
	out := make(tapPlan, 0, len(plan))
	for i, planned := range plan {
		if !sacrifices[i] {
			out = append(out, planned)
		}
	}
	for i, planned := range plan {
		if sacrifices[i] {
			out = append(out, planned)
		}
	}
	if slices.EqualFunc(out, plan, func(a, b plannedTap) bool { return a.CardID == b.CardID }) {
		return plan
	}
	return out
}
