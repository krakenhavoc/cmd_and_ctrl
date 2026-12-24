package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// proliferate_age.go is #7629's Config.ProliferateAgesTheirs: a proliferate
// also names an opponent's permanent whose only counters are age counters.
//
// Each age counter makes a cumulative upkeep cost its controller one more
// payment every turn, but the engine's suggested pick (proliferate.go) counts
// only -1/-1 and stun counters as unwanted, so Atraxa left an opponent's
// Mystic Remora at three (judged-299253d8-920-s0). The suggestion is not
// changed: a few age counters are wanted (Braid of Fire's add mana), which is
// also why the bot's own aged permanents keep the engine's answer here.

// ageCounter is the counter a cumulative upkeep adds (game.CounterAge).
const ageCounter = "age"

// proliferatePickValue scores one offered answer to a proliferate prompt:
// proliferateValue, with an opponent's aged permanent worth naming.
func (p *Policy) proliferatePickValue(st *state, ch *protocol.PendingChoiceView, picked []string) float64 {
	if !p.cfg.ProliferateAgesTheirs || ch == nil {
		return proliferateValue(ch, picked)
	}
	wanted := *ch
	wanted.ChooseSuggested = append([]string(nil), ch.ChooseSuggested...)
	for _, id := range picked {
		if c := st.bf[id]; c != nil && c.Controller != st.me && onlyAged(c) {
			wanted.ChooseSuggested = append(wanted.ChooseSuggested, id)
		}
	}
	return proliferateValue(&wanted, picked)
}

// onlyAged reports whether every counter on c is an age counter.
func onlyAged(c *protocol.CardView) bool {
	for kind, n := range c.Counters {
		if n > 0 && kind != ageCounter {
			return false
		}
	}
	return c.Counters[ageCounter] > 0
}
