package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Clear, the Mind — Sorcery {2}{U} (Unknown Event playtest):
//
//	"Spell commander
//	 Target player shuffles their graveyard into their library.
//	 Draw a card."
//
// "Spell commander (This card can be your commander. In Limited, it can partner like other monocolored legends.)": a deck-construction
// clause the deck checker reads off the oracle text (deck/commander_variants.go, S7-22); in the game the card is an ordinary spell that is
// cast from the command zone with the commander tax and goes back there (CR 903.8, CR 903.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "48699c1c-e3df-40c2-87b2-ea4d51feefa2",
		Name:         "Clear, the Mind",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Draws: 1},
		OnResolve:    effects.ShuffleTargetsGraveyardThenDraw,
	})
}
