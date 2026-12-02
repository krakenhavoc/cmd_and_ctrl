package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Piper's Melody — Sorcery {G} (Odyssey, S82 gap batch d019, #5613):
//
//	"Shuffle any number of target creature cards from your graveyard into your
//	 library."
//
// Renewing Touch's clause, built by OldD019ShuffleAnyNumberOfCreatureCardsIntoLibrary.
func init() {
	effects.Register(effects.OldD019ShuffleAnyNumberOfCreatureCardsIntoLibrary("1ed80dd0-0980-4830-aad2-5b78ca373098", "Piper's Melody"))
}
