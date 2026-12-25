package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// upkeep_row_life.go is Config.PriceUpkeepLifeRows (#8168): a your_upkeep
// row that costs its controller life each firing is an engine row worth the
// life less, as a your_first_main row is (first_main_rows.go, #7654).
//
// bot110's precon games priced Phyrexian Arena as a bare enchantment
// (+0.90) in all 19 of its windows: its upkeep draw declared nothing, so
// the round-4 plan Zulaport Cutthroat → Theater of Horrors (+4.48) went
// first. The card now declares `fires: your_upkeep` with its card and the
// 1 life a firing costs. The row yields a card each upkeep over
// engine_yield.go's window. The life is charged for the whole window at
// once on LifeCostValue's curve, so a seat near DangerLife is not sold a
// card for life it cannot spare. A yield below zero counts as none: the
// bot then prices the permanent by its body alone. With the switch off such
// a row yields nothing, as before the card declared it, so the arena's
// `heuristic-without:PriceUpkeepLifeRows` is develop's Arena.

// upkeepRowYield is what a your_upkeep row whose one firing is worth
// `once` yields seat over the window.
func (st *state) upkeepRowYield(cfg Config, pp *protocol.PurposeView, once float64, seat string) float64 {
	v := once * engineTurns
	if pp.ControllerLosesLife <= 0 {
		return v
	}
	if !cfg.PriceUpkeepLifeRows {
		return 0
	}
	if e := st.evals[seat]; e != nil && !e.CantLoseLife {
		v -= st.w.LifeCostValue(e.Life, pp.ControllerLosesLife*engineTurns)
	}
	return max(v, 0)
}
