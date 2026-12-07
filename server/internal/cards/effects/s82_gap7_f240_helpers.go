package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f240_helpers.go — shared pieces of the GAP7 batch f240 cards (#6479).

// mercenaryCantBlockSlug is the catalog identity of the Mercenary token.
const mercenaryCantBlockSlug = "mercenary-cant-block"

// printedMercenaryCantBlockToken is Mzed's 1/1 red Mercenary creature token
// with "This creature can't block." A catalog template because the clause is
// a static the token always prints.
func printedMercenaryCantBlockToken() TokenTemplate {
	return TokenTemplate{
		Slug: mercenaryCantBlockSlug,
		Card: game.Card{
			Name:      "Mercenary",
			TypeLine:  "Token Creature — Mercenary",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"R"},
		},
		Static: []game.StaticAbility{RestrictSelf(game.CantBlock)},
		Text:   "This creature can't block.",
	}
}

// MercenaryCantBlockToken is the Mercenary's card value for CreateToken.
func MercenaryCantBlockToken() game.Card {
	return TokenFromCatalog(printedMercenaryCantBlockToken)
}
