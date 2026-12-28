package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// devour_counter_rows.go is Config.DevourCountsCounterRows (#9419): a
// creature that devours is paid for its counters by its own upkeep row too.
//
// Mycoloth makes a 1/1 Saproling for each +1/+1 counter on it at the
// beginning of its controller's upkeep, and declares so (Purpose.Fires
// your_upkeep, TokensCounted source_plus_one_counters). devourValue read a
// counter as a point of power and of toughness only, so two counters were
// worth less than a 2/2 Wolf token, and Mycoloth ate none of four.
//
// Each counter is now also worth one TokenWeight a firing over
// engine_yield.go's window. Unlike a permanent's own yield this one is
// bought with creatures already on the board, and it is lost whole if the
// devourer dies, so each firing counts only for the chance the devourer is
// still there: counterRowSurvival for every round of opponents' turns.

// counterRowSurvival is the chance the devourer lives through one round of
// the opponents' turns.
const counterRowSurvival = 0.5

// devourCounterRowGain is what one +1/+1 counter on the entering creature of
// devour prompt ch makes through its own upkeep rows.
func (p *Policy) devourCounterRowGain(st *state, ch *protocol.PendingChoiceView) float64 {
	if !p.cfg.DevourCountsCounterRows {
		return 0
	}
	c := st.enteringCard(ch.Source)
	if c == nil || c.Unimplemented || c.CantHaveCounters {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "your_upkeep" || r.Purpose.TokensCounted != "source_plus_one_counters" {
			continue
		}
		alive := 1.0
		for range engineTurns {
			alive *= counterRowSurvival
			v += alive * p.cfg.TokenWeight
		}
	}
	return v
}
