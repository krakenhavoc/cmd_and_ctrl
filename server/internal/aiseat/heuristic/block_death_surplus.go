package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_death_surplus.go is #7723's Config.BlockDeathSurplus.
//
// blockLossValue charges each blocker the bot loses its blockerLoss less
// what the bot's death payoffs return for it (ownDeathCredit, #6796),
// never below zero. So a payoff could make a death free but never worth
// having, and the surplus was dropped: under the bot's own Butcher of
// Malakir ("whenever Butcher or another creature you control dies, each
// opponent sacrifices a creature") a 1/1 Vampire token would not chump
// a 7/6 at 34 life (judged-c4dd01c6-1379-s0), because 7 life at 34 was
// worth less than the counter Elenda gets for the death
// (deathGrowthCost), and the two edicts counted for nothing past the
// token's own 0.87.
//
// With the switch on, a creature token that is not a commander is
// charged its loss less the credit even when that is below zero: its
// death pays the surplus, once, as that blocker is one of the deaths
// the block adds (the gang's loss less the loss without it). A nontoken
// creature and a commander keep the floor: a card, or a commander that
// comes back dearer, is not thrown in front of an attacker for its
// payoff, and a token worth more than the payoff (a big token) is still
// charged what is left (#7723's guard).

// netDeathLoss is what blocker blk's death in a block costs, given its
// blockerLoss l and what the bot's payoffs return for it (credit,
// ownDeathCredit as sweptDeathCredit leaves it): l less credit, floored
// at zero except for a creature token with the switch on.
func (p *Policy) netDeathLoss(blk *protocol.CardView, l, credit float64) float64 {
	net := l - credit
	if p.cfg.BlockDeathSurplus && blk.IsToken && !blk.IsCommander {
		return net
	}
	return max(net, 0)
}
