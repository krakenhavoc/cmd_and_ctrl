package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// end_step_discover.go is #8388's Config.PriceEndStepDiscover.
//
// Chimil, the Inner Sun ("At the beginning of your end step, discover
// 5") declared no purpose on its end-step row, and firingValue had no
// discover term even for a row that did: #4978's discover rider
// (riders.go) is priced only for a one-shot cast, enters effect or
// activation. So Chimil was a bare +2.90 six-mana permanent; in #3615
// judged85 it was offered 13 times in 2 games and never cast, losing to
// Deeproot Historian on eight lands.
//
// A row that fires at its controller's end step and declares a discover,
// with no targets, now yields one discover per turn over engineTurns,
// each priced as riders.go prices one: the card it finds plus
// DiscoverPerMana for each point of N, the mana its free cast saves.

// endStepDiscoverYield is what an end-step row pp's discover yields over
// the engine window. Zero when the Config does not price it or the row
// declares no discover.
func (st *state) endStepDiscoverYield(cfg Config, pp *protocol.PurposeView) float64 {
	if !cfg.PriceEndStepDiscover || pp.Discover <= 0 || pp.Targets != nil {
		return 0
	}
	return engineTurns * (st.w.Hand + cfg.DiscoverPerMana*float64(pp.Discover))
}
