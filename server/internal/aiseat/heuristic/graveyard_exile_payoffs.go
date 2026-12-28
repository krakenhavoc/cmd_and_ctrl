package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_exile_payoffs.go is Config.GraveyardExilePaysPayoffs (#8220):
// a graveyard exile of the bot's own is charged the life it costs the bot
// when the graveyard's owner is paid for cards leaving it.
//
// In judged-6e67dd6b-2169-s1 the bot, at 8 life, held Sentinel Totem
// across from Syr Konrad, the Grim ("whenever ... a creature card leaves
// your graveyard, Syr Konrad deals 1 damage to each opponent"), whose
// controller had five creature cards in the graveyard. graveyardExileHold
// priced "Exile all graveyards" at +9.00 by the cards it took and nothing
// for the 5 damage back, more than half the bot's life.
//
// With the switch, an exile that the bot activates or casts is charged
// LifeCostValue of what each opposing graveyard_leave_payoff row
// (stack_graveyard_kill.go reads the same rows, #6767) takes from it, and
// refused when that would take the bot below LifeFloor, as #6917 charges a
// kill's death drains:
//
//   - a one-shot exile of whole graveyards (graveyard_exile_hold.go), each
//     exiled graveyard's owner paid for all of it;
//   - a declared pick of one graveyard card (graveyardExileValue).
//
// What the same rows take from the other opponents is not credited, as it
// is not for a kill's or a sweep's drains.

// graveyardLeaveCost is what the opponents' permanents charge the bot when
// `leaving`, cards by the seat whose graveyard holds them, leave, and whether the move must be refused
// because it would take the bot below LifeFloor.
func (p *Policy) graveyardLeaveCost(st *state, leaving map[string][]*protocol.CardView) (float64, bool) {
	if !p.cfg.GraveyardExilePaysPayoffs || (st.myEval != nil && st.myEval.CantLoseLife) {
		return 0, false
	}
	loss := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		cards := leaving[c.Controller]
		if len(cards) == 0 || c.Controller == st.me || st.mate(c.Controller) || c.Unimplemented {
			continue
		}
		creatures := 0
		for _, g := range cards {
			if isCreature(g) {
				creatures++
			}
		}
		loss += leavePayoffLoss(c, len(cards), creatures)
	}
	if loss <= 0 {
		return 0, false
	}
	loss *= st.eachLossOn(st.me, true) // #9573
	life := st.myLife()
	if life-loss < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, loss), false
}

// paysForGraveyardLeaving reports whether c has a row leavePayoffLoss reads.
func paysForGraveyardLeaving(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.GraveyardLeavePayoff != nil {
			return true
		}
	}
	return false
}

// leavePayoffLoss is what c's declared graveyard_leave_payoff rows take
// from each opponent when `all` cards, `creatures` of them creature cards,
// leave its controller's graveyard at once.
func leavePayoffLoss(c *protocol.CardView, all, creatures int) int {
	loss := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.GraveyardLeavePayoff == nil {
			continue
		}
		pay := r.Purpose.GraveyardLeavePayoff
		n := all
		if pay.CreatureCards {
			n = creatures
		}
		if pay.OncePerBatch {
			n = min(n, 1)
		}
		loss += n * (pay.DamageEachOpponent + pay.LoseLifeEachOpponent)
	}
	return loss
}
