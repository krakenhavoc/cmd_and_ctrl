package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// sacrifice_punisher_nocost.go — #8391: #7023's poison for a move that
// carries no legal.MoveCost.
//
// valueOf charged moveSacrificePoison beside the move's other cost
// components, after its early return for a move with no MoveCost. A
// Clue's "{2}, Sacrifice this artifact: Draw a card" is mana and a
// self-sacrifice, and its move carries none, so under an opponent's
// Bloodroot Apothecary each crack was the flat +1.20 at any poison.
// data102's seed 10210303 cracked three of them, the last at 8 poison,
// and lost the game to the tenth counter at 25 life.
//
// With Config.SacrificePoisonWithoutCost the same price is charged on
// that path: the poison at PoisonCostValue, and a move that reaches ten
// counters refused as suicide.

// uncostedSacrificePoison is valueOf's answer for a move with no
// MoveCost: v less the poison its sacrifices give the bot, or suicide
// when that poison is the tenth counter.
func (p *Policy) uncostedSacrificePoison(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if !p.cfg.SacrificePoisonWithoutCost {
		return v, reason
	}
	n := p.moveSacrificePoison(st, m)
	if n <= 0 {
		return v, reason
	}
	if poisonCostLethal(st, n) {
		return suicideValue, "its sacrifices would give it a tenth poison counter"
	}
	return v - poisonCostValue(st, n), reason
}
