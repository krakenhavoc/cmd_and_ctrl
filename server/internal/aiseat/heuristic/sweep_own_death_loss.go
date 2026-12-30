package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_own_death_loss.go is Config.PriceSweepOwnDeathLoss (#8441): a
// sweep is charged the life the bot's own death triggers take from it.
//
// sweepDrainCost (#6712, sweep_drains.go) charges a sweep the drains of
// the opponents' death payoffs and skips the bot's own permanents, and
// xLifeSweepCost (#6711) checks an X paid in life on its own. Neither read
// a trigger of the bot's that costs it life when a creature dies. In
// judged89's seed 8909301, round 14, the bot was on 8 life with The
// Master of Keys, a 12/12 flier, against a seat on 6 with no flier. It
// cast Toxic Deluge for 6 (+9.26), paying 6, and its own Life Insurance
// ("Whenever a nontoken creature dies, you lose 1 life and create a
// Treasure token") took 1 for each of the seven nontoken creatures that
// died. The bot died on its own turn.
//
// Life Insurance's row now declares {fires: nontoken_creature_dies,
// controller_loses_life: 1}. With the switch on, each triggered row of the
// bot's that fires on nontoken_creature_dies and declares
// ControllerLosesLife costs it that much for each nontoken creature the
// sweep kills, whoever controls it, times one plus its
// death_extra_triggers (Teysa Karlov). A row on a permanent the sweep
// kills still counts: a leaves-the-battlefield trigger looks back (CR
// 603.10a). The cast pays LifeCostValue of that loss, and it is refused
// when the loss, with the X paid in life and the opponents' drains, would
// take the bot below LifeFloor.

// sweepOwnDeathLoss is the life the bot's own declared death triggers take
// from it when the sweeps resolve at X.
func (st *state) sweepOwnDeathLoss(sweeps []protocol.SweepView, x int, spares map[string]bool) int {
	if len(sweeps) == 0 || st.view == nil {
		return 0
	}
	per := 0
	for _, src := range st.bfCards() {
		if src.Unimplemented || src.Controller != st.me {
			continue
		}
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			if pp := r.Purpose; r.Kind == "triggered" && pp != nil && pp.Fires == "nontoken_creature_dies" && pp.ControllerLosesLife > 0 {
				per += pp.ControllerLosesLife
			}
		}
	}
	if per == 0 {
		return 0
	}
	mult := 1 + st.seatDeathExtraTriggers(st.me)
	return st.expectedDeathLoss(sweeps, x, spares, func(dead map[string]bool) int {
		n := 0
		for _, c := range st.bfCards() {
			if dead[c.InstanceID] && !c.IsToken {
				n++
			}
		}
		return per * n * mult
	})
}

// sweepOwnDeathCost is what the bot's own death triggers cost it for a
// sweep at X cast by card, and whether the cast must be refused.
func (p *Policy) sweepOwnDeathCost(st *state, card *protocol.CardView, sweeps []protocol.SweepView, x int, spares map[string]bool) (float64, bool) {
	if !p.cfg.PriceSweepOwnDeathLoss {
		return 0, false
	}
	loss := st.sweepOwnDeathLoss(sweeps, x, spares)
	if loss <= 0 {
		return 0, false
	}
	life := st.myLife()
	if x > 0 && card != nil && paysXLife(card) {
		life -= x
	}
	if p.cfg.PriceSweepDrains {
		life -= st.sweepDrainLoss(sweeps, x, spares, p.cfg.DrainOthersOnly)
	}
	if life-loss < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, loss), false
}
