package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landing_sacrifice.go is Config.PriceLandingSacrifice (#7652): a
// planeswalker's cast counts the "you may sacrifice a creature. When you
// do, …" ability it can use the turn it lands (Grist, the Hunger Tide's
// −2, "destroy target creature or planeswalker").
//
// landing_ability.go counts the removal a walker can use on landing from
// the legal targets the server lists. A row whose removal hangs on a
// sacrifice has no target clause of its own (the reflexive trigger
// targets), so the server lists nothing for it, and Grist was cast at her
// body alone while a 10/10 flier faced the bot (judged-109f5595-1488-s2).
//
// The row does declare what the sacrifice buys (Purpose.SacrificePayoff)
// on the card in hand, and it is priced as row_sacrifice_payoff.go prices
// the activation once the walker is out: the best creature to give up,
// the payoff less its cost, less the loyalty spent. The loyalty cost is
// the number the row's label starts with, since a hand card's rows carry
// no cost.

// landingSacrificeValue is what the best such row of c adds to its cast,
// or zero.
func (p *Policy) landingSacrificeValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceLandingSacrifice || c == nil || !isType(c, "planeswalker") {
		return 0
	}
	best := 0.0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "activated" || r.Purpose == nil || r.Purpose.SacrificePayoff == nil {
			continue
		}
		cost, ok := labelLoyalty(r.Label)
		if !ok || c.StartingLoyalty+cost < 0 {
			continue
		}
		v := p.bestSacrificePayoff(st, r.Purpose.SacrificePayoff, c) - st.w.Loyalty*float64(max(-cost, 0))
		best = max(best, v)
	}
	return best
}

// labelLoyalty is the signed loyalty cost a row's label starts with
// ("−2: …", "+1: …", "0: …"); ok is false for any other cost.
func labelLoyalty(label string) (int, bool) {
	cost, _, found := strings.Cut(label, ":")
	if !found {
		return 0, false
	}
	n, err := strconv.Atoi(strings.Replace(strings.TrimSpace(cost), "−", "-", 1))
	return n, err == nil
}
