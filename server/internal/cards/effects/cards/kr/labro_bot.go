package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Labro Bot — Host Artifact Creature — Dog {5}, 3/3 (Unstable, #6479 f154):
//
//	"When this creature enters, return target host card or card with augment
//	 from your graveyard to your hand."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability. A
// "card with augment" is one whose catalog row has an augment ability; a host
// is a card with the Host supertype. A target that has left the graveyard
// does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "085db4e5-74a0-494d-8cc3-4ec4c64cea6e",
		Name:         "Labro Bot",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Labro Bot — return target host card or card with augment from your graveyard to your hand", effects.ReturnTargetCardToHand),
				effects.TargetCardInGraveyard("target host card or card with augment from your graveyard", effects.HostCardOrCardWithAugment(), effects.YouOwn()))),
		},
	})
}
