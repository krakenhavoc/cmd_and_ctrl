package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aspect of Mongoose — Enchantment — Aura {1}{G} (Time Spiral, S82 OLD gap
// batch d093, #5596):
//
//	"Enchant creature
//	 Enchanted creature has shroud.
//	 When this Aura is put into a graveyard from the battlefield, return it
//	 to its owner's hand."
//
// Brilliant Halo's return trigger on a shroud grant.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dcc55415-216e-4e18-83d6-43f301359f84",
		Name:         "Aspect of Mongoose",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("shroud")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Aspect of Mongoose — return it to its owner's hand", effects.ReturnThisCardFromYourGraveyardToHand),
		},
	})
}
