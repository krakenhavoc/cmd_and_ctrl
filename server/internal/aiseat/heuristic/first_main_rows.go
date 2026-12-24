package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// first_main_rows.go is Config.PriceFirstMainRows (#7654): a row that
// fires at the beginning of its controller's first main phase is an engine
// row, as an upkeep row is.
//
// With 3 mana the bot cast Garruk's Uprising, which drew nothing on its
// board, over Black Market Connections (judged-56b7c265-707-s3). The
// Connections' trigger had no frequency to declare, so the card was priced
// as a bare enchantment. It now declares `fires: your_first_main` with what
// choosing every bullet does, and the 6 life that costs.
//
// The row fires once a turn over engine_yield.go's window. A permanent cast
// in the first main phase misses this turn's trigger, so the window starts
// on the next turn, as an upkeep row's does. The life is charged for the
// whole window at once on LifeCostValue's curve, so the same row is worth
// little to a seat near DangerLife. A yield below zero counts as none: a
// "choose one or more" lets its controller take the cheap bullets.

// firstMainYield is what a your_first_main row whose one firing is worth
// `once` yields seat over the window.
func (st *state) firstMainYield(cfg Config, pp *protocol.PurposeView, once float64, seat string) float64 {
	if !cfg.PriceFirstMainRows {
		return 0
	}
	v := once * engineTurns
	if e := st.evals[seat]; e != nil && !e.CantLoseLife && pp.ControllerLosesLife > 0 {
		v -= st.w.LifeCostValue(e.Life, pp.ControllerLosesLife*engineTurns)
	}
	return max(v, 0)
}
