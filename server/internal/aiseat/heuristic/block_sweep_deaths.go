package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_sweep_deaths.go is Config.BlockSweepPaysDeaths (#7639): a creature
// the bot's own sweep kills next turn sets off the bot's death payoffs
// then, so dying in a block today does not earn them.
//
// Config.BlockBeforeOwnSweep (#7140) counts a creature the sweep takes for
// a quarter of itself, and left what its death pays (ownDeathCredit) at
// full price. With Damnation in hand and Blood Artist on the battlefield,
// a Vampire token's quarter was less than the drain, so losing it to a 1/1
// Goblin cost nothing and tied with Pawn of Ulamog (2/2), which kills the
// Goblin and lives. The Vampire was offered first
// (judged-7c00e4d3-925-s1).
//
// With the switch on, the credit of a creature the sweep would kill is
// discounted like the creature: the drain comes either way, the payoff's
// own source included, since it sees the creatures that die beside it. An exile or a bounce is no death, so against one the block
// is the only way to be paid, and the credit stays whole.

// sweptDeathCredit is v, what the death of the bot's creature c pays, less
// what the bot's own next sweep would pay for it anyway.
func (p *Policy) sweptDeathCredit(st *state, c *protocol.CardView, v float64) float64 {
	if !p.cfg.BlockSweepPaysDeaths {
		return v
	}
	dies := 0.0
	for i := range st.blockSweep {
		switch s := &st.blockSweep[i]; s.How {
		case "destroy", "damage", "minus", "sacrifice":
			dies = max(dies, st.sweepRemoves(c, s, st.me, 0))
		}
	}
	return v * (1 - min(dies, 1)*(1-blockSweptShare))
}
