package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arcanum Wings — Enchantment — Aura {1}{U} (Future Sight, S82, #5594):
//
//	"Enchant creature
//	 Enchanted creature has flying.
//	 Aura swap {2}{U} ({2}{U}: Exchange this Aura with an Aura card in your
//	 hand.)"
//
// Flying is a layer 6 grant to the host. Aura swap is CR 702.65a's activated
// ability (OldD086AuraSwap): the Aura card chosen from the hand enters
// attached to the same creature and this Aura returns to its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8cc7a78-a627-4e56-b1fc-0b2bd844ef68",
		Name:         "Arcanum Wings",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("flying")},
		Activated:    []effects.ActivatedAbility{effects.OldD086AuraSwap("{2}{U}")},
	})
}
