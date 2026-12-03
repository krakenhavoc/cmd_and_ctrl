package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f165_helpers.go — vocabulary for the Unknown Event cards of S82 batch
// f165 (#6479), on game.PrintedFacts (S7-10).

// PlaytestSpell is the cost predicate for "playtest cards you cast": the
// spell's card is a playtest printing.
func PlaytestSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.PrintedPlaytest() }
}

// ExpansionSymbolIsBlackOrSilver is "a black or silver expansion symbol": the
// symbol of a set is coloured by the rarity of the printing, black for a common
// and silver for an uncommon. A card with no printing (a token, a copy) shows no
// symbol at all.
func ExpansionSymbolIsBlackOrSilver(c *game.Card) bool {
	switch c.PrintedRarity() {
	case "common", "uncommon":
		return true
	}
	return false
}

// BecomeLegendary is the layer 4 Apply of "are legendary" (CR 205.4b): add the
// supertype once.
func BecomeLegendary(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
	for _, s := range c.Supertypes {
		if s == "Legendary" {
			return
		}
	}
	c.Supertypes = append(c.Supertypes, "Legendary")
}
