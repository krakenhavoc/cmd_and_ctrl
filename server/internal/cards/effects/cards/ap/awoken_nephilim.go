package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Awoken Nephilim (Unknown Event playtest card; S82 GAP9 h014, seam S9-07):
//
//	During deck construction, name a Nephilim card originally printed in
//	Guildpact. Awoken Nephilim has that card's color identity and is a copy
//	of that card in all zones except it's also Legendary.
//
// The whole card is its deck-construction choice: the row's "{choice:
// Glint-Eye Nephilim}" (deck/deck_choices.go) names one of the five
// Guildpact Nephilim, the deck checker reads the named card's colour
// identity, and the importer seats the card as a copy of the named card
// with Legendary added (deck.List.seatedCard), in every zone from the
// start of the game. The copied card's abilities are its own catalog
// entry's (the five are all catalog cards); a copy of it copies the
// Legendary exception too (CR 707.9b). The deck checker refuses a deck
// that names none, so Awoken Nephilim never begins a game as itself and
// this entry declares no abilities of its own.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b890b2d4-4baa-4be6-996f-5333a4a767c8",
		Name:         "Awoken Nephilim",
		Completeness: effects.CompletenessFull,
	})
}
