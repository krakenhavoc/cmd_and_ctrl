package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// victim_cards.go is Config.PriceVictimCards (#8831): a kill of one
// opposing creature is worth less by the cards its own death gives its
// controller.
//
// Dinosaur Egg: "When this creature dies, you may discover X, where X is
// its toughness." In bot232's games (seed 12320802, round 5) the bot cast
// Terminate on a 2/5 Egg at +5.25, over a Pantlaza, Sun-Favored it could
// have killed at +3.84, and the Egg's controller discovered 5 for free.
// victim_dies.go counted a victim's tokens and victim_steals.go what it
// steals.
//
// With the switch on, a self_dies row is worth, to the victim's
// controller, a card for each it declares it draws, and for a discover
// what riders.go prices one at: the card it finds plus DiscoverPerMana for
// each point of N, printed or read off the victim (DiscoverCounted, its
// toughness now). victimDiesValue takes that off the kill on the removal's
// scale, beside the tokens. An exile is no death and keeps its full price.

// selfDiesCards is what the cards c's own declared self_dies rows draw or
// discover are worth to its controller when it dies. Zero with the switch
// off.
func (p *Policy) selfDiesCards(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceVictimCards || c == nil || c.Unimplemented {
		return 0
	}
	v := st.selfDiesDraws(c)
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || pp.Fires != "self_dies" {
			continue
		}
		n := pp.Discover
		if pp.DiscoverCounted == "source_toughness" {
			n = max(c.Toughness, 0)
		}
		if n > 0 || pp.DiscoverCounted != "" {
			v += st.w.Hand + p.cfg.DiscoverPerMana*float64(n)
		}
	}
	return v
}
