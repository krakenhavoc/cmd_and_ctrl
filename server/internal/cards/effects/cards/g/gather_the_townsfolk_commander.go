package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gather, the Townsfolk — Sorcery {1}{W} (Unknown Event playtest):
//
//	"Spell commander
//	 Create two 1/1 white Human creature tokens.
//	 Fateful hour — If you have 5 or less life, create five of those tokens instead."
//
// "Spell commander (This card can be your commander. In Limited, it can partner like other monocolored legends.)": a deck-construction
// clause the deck checker reads off the oracle text (deck/commander_variants.go, S7-22); in the game the card is an ordinary spell that is
// cast from the command zone with the commander tax and goes back there (CR 903.8, CR 903.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91766be5-e9ce-4b30-80e8-c9c6bdf08982",
		Name:         "Gather, the Townsfolk",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 2, CreatureTokens: 2},
		OnResolve:    effects.TwoHumansOrFiveAtFatefulHour,
	})
}
