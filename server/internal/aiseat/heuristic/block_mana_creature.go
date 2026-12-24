package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_mana_creature.go is #7732's Config.BlockPricesManaCreatures.
//
// blockerLoss prices a blocker by its body and its rows (CombatValue,
// permanentValue). A mana ability is neither, so a creature that taps
// for mana every turn was priced in a block as its body alone: Gyre
// Engineer (0/1, {T}: add {G}{U}) cost 0.45, less than the 5 life it
// saved at 40 (judged-051f7e10-2480-s1), and the bot chumped a 5/9 with
// it. The removal side already counts an opposing creature's mana
// (#6763, kill_mana_creature.go).
//
// With the switch on, a blocker the bot loses also costs its mana,
// priced as spare_mana.go prices a rock given up to a cost: in full
// (killedManaValue, an untapped rock that makes as much) while the bot
// still needs it, and Config.SpareManaSourceCost once its other sources
// cover what its hand and commander want (manaIsSpare). So Elvish
// Mystic beside eight lands still chumps a 4/5 to keep its controller
// off 2 (blocks1-keep-windgrace-s0), and the chump that keeps the bot
// alive (decideBlock's desperate branch) outweighs either price.

// blockerManaLoss is the mana the bot gives up when its creature c dies
// in a block: zero with the switch off or for a creature that makes no
// repeatable mana.
func (p *Policy) blockerManaLoss(st *state, c *protocol.CardView) float64 {
	if !p.cfg.BlockPricesManaCreatures || !isCreature(c) || c.Controller != st.me {
		return 0
	}
	full := st.w.killedManaValue(c)
	if full > 0 && p.manaIsSpare(st, c, nil) {
		return min(full, p.cfg.SpareManaSourceCost)
	}
	return full
}
