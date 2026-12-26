package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_utility_token.go prices a SPARE utility token given up to pay a
// cost (#8354): the fourth or later copy of a Blood, Clue, Food or Map.
//
// sacrificeCost charged each such token its whole board value however
// many copies the bot kept. In data99's game (seed 9999100, round 14,
// otc-most-wanted) Laurine, the Diversion's "{2}, Sacrifice an artifact
// or creature: Goad target creature" was offered Thought Vessel or any of
// eleven Blood tokens. Each Blood cost 1.60, as though it were the only
// one, while the Vessel, a spare rock (#5085), cost 0.50: the goad was
// paid with the seat's last nonland mana source and its "no maximum hand
// size", and it died the next round with eleven Bloods uncracked.
//
// The rule, with Config.PriceSpareUtilityTokens on: a utility token of
// the bot's is spare when, after the payment, the bot still controls at
// least Config.SpareUtilityTokenKeep (3) other tokens of the same name.
// A spare one costs spareUtilityTokenCost (0.30). The kept copies do
// everything this one does for the turns ahead: a Blood is cracked for
// {1} and a discard, a Clue for {2}, and a turn's mana cracks one or two.
// What the payment gives up is one more crack several turns out, which
// is less than a spare rock's 0.50 (a rock makes mana every turn) and
// more than a Food under a gain lock (0.15, gain_lock.go), which does
// nothing at all.
//
// A utility token here is a noncreature token with no mana ability and
// at least one activated row, every row of it activated: Blood, Clue,
// Food, Map, Gold. A Treasure makes mana, so spareManaCost and
// OneShotManaAsToken price it; a creature token is spare_token.go's.
// Off (BaselineConfig and `heuristic-without:PriceSpareUtilityTokens`)
// every utility token costs its board value.

// spareUtilityTokenCost is what a spare utility token costs.
const spareUtilityTokenCost = 0.30

// spareUtilityToken reports whether c, one of the permanents a cost
// sacrifices (`paid`), is a spare utility token.
func (p *Policy) spareUtilityToken(st *state, c *protocol.CardView, paid []string) bool {
	if !p.cfg.PriceSpareUtilityTokens || p.cfg.SpareUtilityTokenKeep <= 0 || !st.utilityToken(c) {
		return false
	}
	kept := 0
	for i := range st.view.Battlefield.Cards {
		o := &st.view.Battlefield.Cards[i]
		if o.InstanceID == c.InstanceID || o.Name != c.Name || slices.Contains(paid, o.InstanceID) || !st.utilityToken(o) {
			continue
		}
		kept++
		if kept >= p.cfg.SpareUtilityTokenKeep {
			return true
		}
	}
	return false
}

// utilityToken reports whether c is a noncreature token of the bot's
// whose abilities are all activated rows, and none of them makes mana.
func (st *state) utilityToken(c *protocol.CardView) bool {
	if c == nil || !c.IsToken || c.Controller != st.me || isCreature(c) || c.Unimplemented ||
		len(c.ManaAbilities) > 0 || len(c.ActivatedAbilities) == 0 {
		return false
	}
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Kind != "activated" {
			return false
		}
	}
	return true
}
