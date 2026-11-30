package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Puppet Master — Enchantment — Aura {U}{U}{U} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 When enchanted creature dies, return that card to its owner's hand. If
//	 that card is returned to its owner's hand this way, you may pay {U}{U}{U}.
//	 If you do, return this card to its owner's hand."
//
// The dies trigger looks back at the creature as it died (CR 603.10a). The
// payment is offered only when the creature card really reached a hand, and the
// Aura returns only if it is still in the graveyard.
//
// No simplification.
func init() {
	const name = "Puppet Master"
	effects.Register(effects.Spec{
		OracleID:     "42c7e933-f169-444b-917d-b4dca918d989",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.WhenEnchantedCreatureDies(name+" — return that card to its owner's hand", effects.OldB869PuppetMasterReturn),
		},
	})
}
