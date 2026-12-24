package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rampant, Growth — Sorcery {1}{G} (Unknown Event playtest):
//
//	"Spell commander
//	 Search your library for a basic land card, put that card onto the battlefield tapped, then shuffle."
//
// "Spell commander (This card can be your commander. In Limited, it can partner like other monocolored legends.)": a deck-construction
// clause the deck checker reads off the oracle text (deck/commander_variants.go, S7-22); in the game the card is an ordinary spell that is
// cast from the command zone with the commander tax and goes back there (CR 903.8, CR 903.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d07dbd41-b2c1-4ed0-a781-74dde481518b",
		Name:         "Rampant, Growth",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{SearchesLibrary: true, Lands: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.SearchLibrary{
				Player:        ctx.Controller(),
				Predicate:     effects.IsBasicLand,
				Dest:          game.ZoneBattlefield,
				Limit:         1,
				Shuffle:       true,
				TappedOnEntry: true,
				Reason:        "Rampant, Growth — a basic land card",
			}.Apply(ctx)
		},
	})
}
