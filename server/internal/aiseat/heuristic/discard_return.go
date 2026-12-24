package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_return.go is #7242's Config.DiscardSeesReturn: a card that
// returns itself from the graveyard costs little to discard. The bot gave
// Lord Windgrace Aftermath Analyst and kept Bloodghast, which the next land
// would have put onto the battlefield for nothing (judged-7cfe592e-755-s0),
// and gave Currency Converter Whispering Snitch over Master of Death
// (judged-3f9daae6-1343-s3).
//
// The card's row declares the return and its price (Purpose.SelfReturn).
// While the bot could pay that price, by its mana sources and its life, the
// discard is credited FuelRecast of the card's keep value: the share a card
// cast again from the graveyard keeps everywhere else. The credit is taken
// only at a discard; a card put on the bottom of the library earns none, nor
// does a card a permanent of the bot's will exile (`exiles_discard`: Bag of
// Holding).

// returnCredit is what discarding hand card c gives back.
func (st *state) returnCredit(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DiscardSeesReturn || c == nil || !st.returnsItself(c) || st.exilesDiscards() == exilesDiscardAlways {
		return 0
	}
	return min(max(cfg.FuelRecast, 0), 1) * max(st.handKeepValue(cfg, c), 0)
}

// returnsItself reports that a row of c returns it from the graveyard for
// a price the bot can pay.
func (st *state) returnsItself(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		p := c.AbilityRows[i].Purpose
		if p == nil || p.SelfReturn == nil {
			continue
		}
		r := p.SelfReturn
		if manaValue(r.Mana, 0) <= st.manaSources() && (r.Life == 0 || r.Life < st.myLife()) {
			return true
		}
	}
	return false
}
