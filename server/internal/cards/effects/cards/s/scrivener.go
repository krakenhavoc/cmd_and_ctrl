package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scrivener — Creature — Human Wizard {4}{U}, 2/2 (Exodus, S82 OLD gap c025,
// #5626):
//
//	"When this creature enters, you may return target instant card from your
//	 graveyard to your hand."
//
// Moriok Scavenger's optional enters trigger with an instant clause.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "27c37a8d-777a-400d-b096-bde195228ea8",
		Name:         "Scrivener",
		Completeness: effects.CompletenessFull,
		// #6655: its enters trigger returns nothing with none in the graveyard.
		Purpose: game.Purpose{EntersReturnsToHand: "instant"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WhenThisEnters("Scrivener — you may return target instant card from your graveyard to your hand", effects.ReturnTargetedCardToHand),
				effects.TargetCardInGraveyard("target instant card from your graveyard", effects.Instant(), effects.YouOwn())),
				"Scrivener — return the instant card to your hand?"),
		},
	})
}
