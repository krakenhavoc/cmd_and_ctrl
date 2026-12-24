package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_double_strike.go is Config.BlockDoubleStrike (#3615, blocks1): a
// double striker's two hits in what a block reads as coming at the bot.
//
// decideBlock summed connects, which is one hit of the attacker's power,
// so an unblocked double striker counted half its damage in the
// desperate test, the life curve and the damage a block saves. In
// blocks1's blind audit Aurelia, the Law Above (6/6, double strike from
// Embercleave) and three others came at the bot on 23 for 25: it read
// 14, chumped the 5/5 Elemental, and passed a free block of the 3/3
// first-strike Knight with Stella Lee (2/4), ending on 3 rather than 6
// (seed 141807, t08w07).
//
// With the switch on, an unblocked double striker connects for twice
// its power (CR 702.4b). A blocked one with trample assigns its first
// hit past its blockers' lethal damage and, once they are dead, its
// second hit to the player whole, which is twice its power less what
// the blockers absorb; without trample it connects for nothing, as
// before.

// blockConnects is connects with a double striker's second hit, when
// Config.BlockDoubleStrike.
func (p *Policy) blockConnects(atk *protocol.CardView, blockers []*protocol.CardView) int {
	c := connects(atk, blockers)
	if n, ok := p.blockTrampleConnects(atk, blockers); ok {
		c = n
	}
	if !p.cfg.BlockDoubleStrike || !hasKeyword(atk, "double strike") {
		return c
	}
	pw := max(combatPower(atk), 0)
	if len(blockers) == 0 {
		return 2 * pw
	}
	if !hasKeyword(atk, "trample") {
		return 0
	}
	absorb := 0
	for _, b := range blockers {
		absorb += toughAbsorb(atk, b)
	}
	return max(2*pw-absorb, 0)
}
