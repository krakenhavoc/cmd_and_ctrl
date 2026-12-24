package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Anarchist — Creature — Human Wizard {4}{R} 2/2 (Exodus, #5626):
//
//	"When this creature enters, you may return target sorcery card from your
//	 graveyard to your hand."
//
// Moriok Scavenger's optional graveyard return, over a sorcery card. The target
// is chosen as the trigger goes on the stack (CR 603.3d), the "may" is decided
// as it resolves, and a card that has left the graveyard by then is not
// returned (CR 608.2b). With no sorcery card in the graveyard the trigger is
// removed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82b9ad93-df75-4417-9746-798db8fe6ba0",
		Name:         "Anarchist",
		Completeness: effects.CompletenessFull,
		// #6655: its enters trigger returns nothing with none in the graveyard.
		Purpose: game.Purpose{EntersReturnsToHand: "sorcery"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WhenThisEnters("Anarchist — you may return target sorcery card from your graveyard to your hand", effects.ReturnTargetedCardToHand),
				effects.TargetCardInGraveyard("target sorcery card from your graveyard", effects.Sorcery(), effects.YouOwn())),
				"Anarchist — return the sorcery card to your hand?"),
		},
	})
}
