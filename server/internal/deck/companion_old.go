package deck

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// companion_old.go — S82 GAP10 seam S10-03 (#6479): The Companion of the
// Wilds' companion condition, judged by printing (deck_by_printing.go):
//
//	"Old Companion — Your starting deck contains only cards from WOE, WOC,
//	 and playtest cards."
//
// A card is from WOE or WOC when the printing the deck names is in Wilds
// of Eldraine or its Commander set (Scryfall's set codes "woe" and "woc");
// it is a playtest card when Scryfall's promo types say "playtest"
// (IsPlaytestPrinting). The condition exempts nothing else, basic lands
// included: a deck names a WOE basic land printing to keep one. The game
// half, the cast from outside the game, is game/companion_old.go.

// companionOfTheWildsOracleID is The Companion of the Wilds.
const companionOfTheWildsOracleID = "83e89b97-c83f-4db8-8940-d8b533fe2391"

// oldCompanionSets are the set codes Old Companion admits.
var oldCompanionSets = map[string]bool{"woe": true, "woc": true}

// oldCompanionAllows is Old Companion's test for one card.
func oldCompanionAllows(c cards.Card) bool {
	return oldCompanionSets[strings.ToLower(c.SetCode)] || IsPlaytestPrinting(c)
}

func init() {
	companionConditions[companionOfTheWildsOracleID] = companionCondition{
		Text: "your starting deck may contain only cards from WOE, WOC, and playtest cards",
		Offenders: offendersEach(func(c cards.Card) bool {
			return !oldCompanionAllows(c)
		}),
	}
}
