package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cartographer — Creature — Human {2}{G} 2/2 (Exodus, #5626):
//
//	"When this creature enters, you may return target land card from your
//	 graveyard to your hand."
//
// Moriok Scavenger's optional graveyard return, over a land card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "50d33663-5d83-4e3c-9ed7-074fe29a9fc8",
		Name:         "Cartographer",
		Completeness: effects.CompletenessFull,
		// #6655: its enters trigger returns nothing with none in the graveyard.
		Purpose: game.Purpose{EntersReturnsToHand: "land"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WhenThisEnters("Cartographer — you may return target land card from your graveyard to your hand", effects.ReturnTargetedCardToHand),
				effects.TargetCardInGraveyard("target land card from your graveyard", effects.Land(), effects.YouOwn())),
				"Cartographer — return the land card to your hand?"),
		},
	})
}
