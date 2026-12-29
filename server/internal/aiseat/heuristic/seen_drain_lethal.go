package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_drain_lethal.go is Config.SeenDrainKills (#10034): an opposing
// permanent that took the bot's life or more outside combat over the last
// round is priced as what kills the bot, and instant removal at it is not
// held.
//
// In look26's seed 2626201 (round 9) gruul-counters was on 3 life across
// from Mirkwood Bats and Smothering Tithe. Every card a seat drew made a
// Treasure, and every Treasure made and cracked drained the bot for 1: 6
// life in the round before. Lightning Bolt was held at the Bats in every
// window ("hold for an opponent's turn"), and the Bats' fourth drain in
// heuristic1's turn, its third that turn, killed the bot with the Bolt in hand. The Bats'
// row declares only death_payoff, so neither the token engine
// (token_engine_lethal.go) nor the draw punisher (draw_punisher_lethal.go)
// sees it, and the drains come from other cards' events.
//
// What every declaration misses, the log shows: each life change names the
// card that caused it (aiseat.SeenLossBySource). When what one opposing
// permanent took from the bot over the last round, combat left out,
// reaches the bot's life, the next round's events will most likely do it
// again before the bot's next turn. Removal at it then has the floor of a
// token engine that kills next turn (engineKillShare), and a hold, which
// waits for an opponent's end step, waits through the drains.

// seenDrainLethal reports whether opposing permanent c took at least the
// bot's life from it outside combat over the last round.
func (st *state) seenDrainLethal(cfg Config, c *protocol.CardView) bool {
	if !cfg.SeenDrainKills || c == nil || c.Controller == st.me || st.seat == nil || st.seat.Life <= 0 ||
		st.myEval == nil || st.myEval.CantLoseLife {
		return false
	}
	if st.seenLoss == nil {
		st.seenLoss = aiseat.SeenLossBySource(st.view, st.seat.Seat)
		if st.seenLoss == nil {
			st.seenLoss = map[string]int{}
		}
	}
	return st.seenLoss[c.InstanceID] >= st.seat.Life
}
