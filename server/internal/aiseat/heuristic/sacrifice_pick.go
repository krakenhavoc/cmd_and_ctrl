package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_pick.go is #7241: a sacrifice the bot picks (an edict's
// choose_cards with the sacrifice destination, a sacrifice_choice)
// counts the death payoffs the sacrifice fires.
//
// Each pick was priced at sacrificeLoss alone, so the payoff with the
// smallest body went first. #3615's judged24 window: the bot's own
// Fleshbag Marauder resolved, and the bot sacrificed Vindictive Vampire
// (2/3, "whenever another creature you control dies, 1 damage to each
// opponent") to keep the spent Fleshbag (3/1), whose death would have
// fired the Vampire and Syr Konrad. A payoff sacrificed does not see its
// own death, so picking it costs the drain it would have dealt.
//
// With Config.SacrificePickPayoffs each of the bot's own creatures in a
// pick is credited Config.DeathPayoff for each `death_payoff` row that
// stays on its battlefield (deathPayoffRows, which leaves out every
// permanent the pick names), the term sacrificeCost already applies to a
// sacrifice paid as a cost (sacrifice.go).

// sacrificePickValue scores giving up the permanents `ids` on a
// sacrifice pick: higher is better, so it is the negative of their loss
// plus the death payoffs that fire on the bot's own creatures among them.
func (p *Policy) sacrificePickValue(st *state, ids []string, lookup func(string) *protocol.CardView) float64 {
	var v float64
	creatures := 0
	for _, id := range ids {
		c := lookup(id)
		if c == nil {
			continue
		}
		v -= st.sacrificeLoss(p.cfg, c)
		if c.Controller == st.me && isCreature(c) {
			creatures++
		}
	}
	if p.cfg.SacrificePickPayoffs && p.cfg.DeathPayoff != 0 && creatures > 0 {
		v += p.cfg.DeathPayoff * float64(creatures*st.deathPayoffRows(ids))
	}
	return v
}
