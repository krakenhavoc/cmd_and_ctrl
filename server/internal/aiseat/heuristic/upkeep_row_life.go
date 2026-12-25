package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// upkeep_row_life.go is Config.PriceUpkeepRowLife (#8169, data89): a row
// that fires at the beginning of its controller's upkeep and costs that
// player life each time it does.
//
// Phyrexian Arena's "At the beginning of your upkeep, you draw a card and
// you lose 1 life." declared nothing, so the cast was a bare enchantment
// (+0.90) in every one of its 21 offers. At 40 to 62 life (seed 8989302,
// rounds 3 to 12) the seat cast Kodama's Reach, Cemetery Tampering,
// Obsessive Skinner and Zulaport Cutthroat over it and never cast it. The
// row now declares `fires: your_upkeep`, one draw and the 1 life a firing
// costs.
//
// It is priced like a Black Market Connections row (first_main_rows.go):
// one firing over engine_yield.go's window, less the window's life on
// LifeCostValue's curve. So the same Arena is worth little to a seat near
// DangerLife. A yield below zero counts as none. Off, a your_upkeep row
// that declares a life cost is not read at all, as before it declared one.

// upkeepRowYield is what a your_upkeep row whose one firing is worth
// `once` yields seat over the window.
func (st *state) upkeepRowYield(cfg Config, pp *protocol.PurposeView, once float64, seat string) float64 {
	if pp.ControllerLosesLife <= 0 {
		return once * engineTurns
	}
	if !cfg.PriceUpkeepRowLife {
		return 0
	}
	v := once * engineTurns
	if e := st.evals[seat]; e != nil && !e.CantLoseLife {
		v -= st.w.LifeCostValue(e.Life, pp.ControllerLosesLife*engineTurns)
	}
	return max(v, 0)
}
