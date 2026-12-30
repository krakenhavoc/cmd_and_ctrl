package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// engine_value.go prices two permanents by what they will be on the
// battlefield rather than what their card in hand looks like (#6595).
//
//   - A planeswalker enters with its printed loyalty (CR 306.5b), and the
//     board prices a planeswalker by its loyalty counters. A card in hand
//     has none, so the cast price was the walker at zero loyalty, below
//     what the board would say once it resolved: Elspeth, Sun's Champion
//     at 3.00, below a 2/2. The cast now prices the walker with
//     `starting_loyalty` counters on it (Config.PricePlaneswalkerLoyalty).
//
//   - A permanent whose only mana abilities sacrifice another permanent
//     (Ashnod's Altar: "Sacrifice a creature: Add {C}{C}") is not a mana
//     source: it makes nothing without fodder. The cast priced it as one,
//     less the card it costs, and it was never cast. It is now a utility
//     permanent, plus what it is worth as a sacrifice outlet: each
//     creature token the bot controls, up to outletFodderCap, can be
//     sacrificed to every death payoff the bot controls, at
//     Config.DeathPayoff a payoff (Config.PriceSacOutlets).

// outletFodderCap is how many of the bot's creature tokens an outlet's
// price counts: the ones it would sacrifice over a turn or two.
const outletFodderCap = 3

// planeswalkerBody is c with its starting loyalty as loyalty counters,
// when c is a planeswalker card with none yet; c otherwise.
func (p *Policy) planeswalkerBody(c *protocol.CardView) *protocol.CardView {
	if !p.cfg.PricePlaneswalkerLoyalty || c == nil || c.StartingLoyalty <= 0 ||
		!isType(c, "planeswalker") || c.Counters["loyalty"] > 0 {
		return c
	}
	out := *c
	out.Counters = make(map[string]int, len(c.Counters)+1)
	for k, v := range c.Counters {
		out.Counters[k] = v
	}
	out.Counters["loyalty"] = c.StartingLoyalty
	return &out
}

// sacrificeOnlyMana reports whether every mana ability of c sacrifices
// another permanent and none taps it: a sacrifice outlet that adds mana,
// not a mana source.
func sacrificeOnlyMana(c *protocol.CardView) bool {
	if c == nil || len(c.ManaAbilities) == 0 || isLand(c) || isCreature(c) {
		return false
	}
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.TapCost || !ab.SacrificesOther {
			return false
		}
	}
	return true
}

// outletCastValue is what casting a sacrifice-outlet permanent c is
// worth, when Config.PriceSacOutlets prices it: its utility value plus
// its outlet value. ok is false for any other card, which keeps its
// price.
func (p *Policy) outletCastValue(st *state, c *protocol.CardView) (float64, bool) {
	if !p.cfg.PriceSacOutlets || !sacrificeOnlyMana(c) {
		return 0, false
	}
	v := st.w.utilityPermanentValue(c)
	payoffs := st.deathPayoffRows(nil)
	if payoffs == 0 || p.cfg.DeathPayoff == 0 {
		return v, true
	}
	fodder := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.IsToken && isCreature(b) {
			fodder++
		}
	}
	return v + p.cfg.DeathPayoff*float64(payoffs*min(fodder, outletFodderCap)), true
}
