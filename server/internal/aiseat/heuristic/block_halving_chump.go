package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_halving_chump.go is Config.BlockChumpsHalvers (#10137): a chump
// in front of a halving attacker at high life.
//
// BlockHalvingHits (block_halving.go, #6791) counts the half of the
// bot's life Shredder, Shadow Master's hit takes, but above
// BlockChumpLife the block prices that life at MarginalLife, 0.12 a
// point. At a four-seat table 16 to 26 life came out below a 1/2 and a
// card: judged138's seed 13810402, round 5, the bot on 28 kept Cruel
// Celebrant off a Shredder 5/5, went to 9 and was eliminated the next
// round; seed 13810401 had two more (37 → 13 and 46 → 20).
//
// With the switch on, a block that stops a halving attacker's hit and
// saves at least BlockHalverChumpShare of the bot's life is priced at
// the desperate rate (desperateSaved), as a chump to survive is. The
// bot's commander is never spent this way: its recast tax and the
// commander's own value are what the ordinary price weighs. The owner
// chose this rule on #10137 (option (b), "chump big halves"), so it is
// on in DefaultConfig.

// halverChumpPays reports whether a block of atk by gang, where have
// blocked it before and adding are the creatures it adds, saves enough
// of life from a halving attacker to be priced as a chump to survive.
func (p *Policy) halverChumpPays(h halving, atk *protocol.CardView, have, gang, adding []*protocol.CardView, life, saved int) bool {
	if !p.cfg.BlockChumpsHalvers || atk == nil || life <= 0 || !h.halvers[atk.InstanceID] {
		return false
	}
	// The block must stop the hit outright: a trampler still connects.
	if connects(atk, have) <= 0 || connects(atk, gang) > 0 {
		return false
	}
	for _, c := range adding {
		if c.IsCommander {
			return false
		}
	}
	return float64(saved) >= p.cfg.BlockHalverChumpShare*float64(life)
}
