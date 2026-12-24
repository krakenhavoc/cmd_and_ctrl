package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counted_tokens_bank.go is Config.SacrificeReadsCountedTokens (#8006).
//
// A permanent whose own activated row makes a creature token for each
// counter on it banks those tokens as the counters pile up: Crowded
// Crypt's "{4}{B}{B}, {T}, Sacrifice this artifact: Create a 2/2 black
// Zombie creature token with decayed for each corpse counter on this
// artifact", Twitching Doll's Spider per counter. countedTokensRowValue
// (victim_dies.go) prices that row by its tokens, but a sacrifice paid
// to ANOTHER source's cost (sacrificeCost) charged only the permanent's
// board value, as a spare mana rock for the Crypt. In data76's seed
// 7676104, round 11, the bot sold a Crypt with 13 corpse counters to
// Trading Post's "Sacrifice an artifact: Draw a card" at +0.70, just
// above its Sword of the Squeak.
//
// With the switch on, such a sacrifice also costs the tokens the row has
// banked, each at the declared size. The row's own activation, which
// sacrifices its source to make them, is priced in moves.go and is not a
// sacrificeCost. A count by the lands its controller controls (Garruk's
// −6) is not banked on the permanent and is left out.

// countedTokensBank is what the creature tokens c's own counted-token
// activated rows would make right now are worth to its controller, at
// each token's declared size. Zero with the switch off or for a
// permanent with no such row.
func (p *Policy) countedTokensBank(st *state, c *protocol.CardView) float64 {
	if !p.cfg.SacrificeReadsCountedTokens || c == nil || c.Unimplemented {
		return 0
	}
	var v float64
	bank := func(pp *protocol.PurposeView) {
		if pp != nil && pp.TokensCounted != "" && pp.TokensCounted != tokensByLands {
			v += st.countedTokensValue(c, pp)
		}
	}
	// The controller's frame carries the activated rows themselves; a
	// view without them still lists each row's purpose among its
	// ability rows.
	if len(c.ActivatedAbilities) > 0 {
		for i := range c.ActivatedAbilities {
			bank(c.ActivatedAbilities[i].Purpose)
		}
		return v
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Kind == "activated" {
			bank(c.AbilityRows[i].Purpose)
		}
	}
	return v
}
