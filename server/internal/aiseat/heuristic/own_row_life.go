package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// own_row_life.go is Config.ChargeOwnRowLife (#10344): an activation of
// the bot's own costs it the life its row says its controller loses.
//
// judged158, seed 15830001, round 9: dsc-endless-punishment on 1 life
// activated Professor Onyx's +1 ("You lose 1 life. Look at the top three
// cards of your library…") at +0.90 and lost the game on the spot. The
// life is the ability's effect, not its cost (CR 118.1), so no MoveCost
// carried it, and the row declared only the two cards it mills (#10152).
// The row now declares ControllerLosesLife, as an any-player row does for
// the permanent's controller (ADR 0106 §1 decision 8) and an upkeep row
// does for one firing (#8168). On the bot's own battlefield row the
// controller is the activator, the bot. With the switch on, the life comes
// off the activation's price at LifeCostValue (small at Commander totals,
// steep in the danger zone), and a row whose loss is the bot's last life
// is the loss of the game (CR 704.5a), priced as suicideValue.

// ownRowLifeLoss is the life activating m takes from the bot: what its
// own battlefield row declares its controller loses.
func (p *Policy) ownRowLifeLoss(st *state, m legal.Move) int {
	if !p.cfg.ChargeOwnRowLife || m.Kind != legal.KindActivate || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || row.AnyPlayer || row.Purpose == nil {
		return 0
	}
	return row.Purpose.ControllerLosesLife
}

// chargeOwnRowLife takes the life an own row's activation costs off its
// price, and reports whether that life is the bot's last: such an
// activation is never worth making, whatever else it buys.
func (p *Policy) chargeOwnRowLife(st *state, m legal.Move, v float64, reason string) (float64, string, bool) {
	n := p.ownRowLifeLoss(st, m)
	if n <= 0 {
		return v, reason, false
	}
	life := st.myLife()
	if n >= life {
		return suicideValue, "activation declined: the life it loses is the bot's last", true
	}
	return v - st.w.LifeCostValue(life, n), reason + " (it costs the bot life)", false
}
