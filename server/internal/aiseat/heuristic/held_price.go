package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// held_price.go is tap92's Config.HeldPriceNow (#9666): a card the bot
// holds is priced at what the engine would charge for it now.
//
// A counterspell has no cast on offer while the stack is empty, so no
// move states its cost, and the hold-up read its printed ManaCost. Under
// an opponent's Thalia, Guardian of Thraben or a Sphere of Resistance
// that is one mana short, so a creature beside it tapped the land the
// counter needed. Under the bot's own Medallion it is one mana long. The
// engine now stamps `cast_prices` on its owner's hand card when a cost
// modifier moves the printed path, as it already did for the command zone
// (commander tax and modifiers in one total), and this file reads it.

// heldCostString is the cost string a held card `c` in the bot's hand or
// command zone is cast for: the engine's price for its printed path when
// one is stamped and HeldPriceNow is on, else its printed ManaCost.
// stamped is true for the engine's price, which already holds any
// commander tax.
func (st *state) heldCostString(c *protocol.CardView) (cost string, stamped bool) {
	if st.heldPriceNow {
		for _, p := range c.CastPrices {
			if p.AlternativeCost == "" && p.Cost != "" {
				return p.Cost, true
			}
		}
	}
	return c.ManaCost, false
}

// heldManaCost is heldCostString parsed, with X as zero.
func (st *state) heldManaCost(c *protocol.CardView) manaCost {
	s, _ := st.heldCostString(c)
	return parseManaCost(s, 0)
}

// commanderManaCost is what commander `c` in the bot's command zone is
// cast for: the engine's stamped total, or the printed cost plus {2} for
// each earlier cast (CR 903.8).
func (st *state) commanderManaCost(c *protocol.CardView) manaCost {
	s, stamped := st.heldCostString(c)
	cost := parseManaCost(s, 0)
	if !stamped && st.seat != nil {
		cost.generic += 2 * st.seat.CommanderCasts[c.InstanceID]
	}
	return cost
}
