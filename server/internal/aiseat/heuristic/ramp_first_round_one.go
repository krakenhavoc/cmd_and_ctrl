package heuristic

// ramp_first_round_one.go is Config.RampFirstRoundOne (#8049, bot82).
// The owner's decision of 2026-12-21 (#6655, ramp_first.go) puts a mana
// rock or a ramp spell ahead of a small creature on the bot's own turns 2
// and 3. On turn 1 the two are on offer together only beside fast mana,
// and there the rock is worth the most: at seed 8203004 otc-desert-bloom
// played Command Tower and Sol Ring, then cast Walking Ballista for X=1
// (+1.28) over Mind Stone (+0.80), which would have made five mana on
// turn 2 for a hand holding a seven-drop.
//
// With the switch on, rampFirst's rounds start at 1. Everything else
// about the rule is unchanged.

// rampFirstFrom is the first round rampFirst covers.
func (p *Policy) rampFirstFrom() int {
	if p.cfg.RampFirstRoundOne {
		return 1
	}
	return rampFirstFirstRound
}
