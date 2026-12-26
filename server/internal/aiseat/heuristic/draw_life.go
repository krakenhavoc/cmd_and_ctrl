package heuristic

import "math"

// draw_life.go is Config.PriceDrawLife (#8385): a draw whose controller
// loses 1 life for each card it draws is charged that life.
//
// Champion of Dusk ("you draw X cards and you lose X life, where X is the
// number of Vampires you control") priced its X cards by the tribe once
// PriceSubtypeCountedDraws read them, but the X life was free: beside
// eight Vampires the bot paid 8 life for nothing it could see. The card
// now declares DrawLosesLife beside its counted draw, and the cast is
// charged the life at LifeCostValue (small at Commander totals, steep in
// the danger zone). A draw that would take the bot's life to 0 or less is
// the loss of the game (CR 704.5a), priced as suicideValue. Off, the
// arena's `heuristic-without:PriceDrawLife`, the life is free as before.

// drawLifeCost is what the life a DrawLosesLife draw of `drawn` cards
// takes from the bot costs it.
func (p *Policy) drawLifeCost(st *state, ps purposeSet, drawn float64) float64 {
	if !p.cfg.PriceDrawLife || !ps.drawLosesLife || drawn <= 0 || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	loss, life := int(math.Ceil(drawn)), st.myLife()
	if loss >= life {
		return -suicideValue
	}
	return st.w.LifeCostValue(life, loss)
}
