package deck

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"

// companion_lutri_pauper_otter.go — Lutri, Pauper Otter's companion
// condition (Mystery Booster 2 playtest, S82 #6479):
//
//	"Companion — Your starting deck contains no cards with a silver, gold,
//	 orange, or purple expansion symbol."
//
// The expansion symbol's colour is the printing's rarity: silver is
// uncommon, gold rare, orange mythic rare, purple special (Scryfall's
// "special" and "bonus"). So every card in the starting deck must be a
// printing whose rarity is common, the black symbol. It is a fact about
// the physical card, so it is judged on the printing the deck names
// (ADR 0192: a set code and collector number, or a Scryfall ID), and on
// the default printing for a card the list names without one; a player
// whose list names only card names names common printings to meet it.
// A printing with no rarity in the data can't be shown to pass, so it
// breaks the condition: stricter than printed, never looser.
func init() {
	companionConditions[lutriPauperOtterOracleID] = companionCondition{
		Text:      "your starting deck may contain only cards with a common (black) expansion symbol, so no silver, gold, orange or purple symbol",
		Offenders: offendersEach(func(c cards.Card) bool { return c.Rarity != "common" }),
	}
}

// lutriPauperOtterOracleID is Lutri, Pauper Otter.
const lutriPauperOtterOracleID = "ffb6e274-dc19-4280-8dcd-020c5920ede2"
