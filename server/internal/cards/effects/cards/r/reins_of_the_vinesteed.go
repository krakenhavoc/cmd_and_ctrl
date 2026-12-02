package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reins of the Vinesteed — Enchantment — Aura {3}{G} (Morningtide, #5592):
//
//	"Enchant creature
//	 Enchanted creature gets +2/+2.
//	 When enchanted creature dies, you may return this card from your graveyard to the
//	 battlefield attached to a creature that shares a creature type with that creature."
//
// The +2/+2 is PumpAttached (layer 7c). The dies trigger is Minion's Return's: it is
// harvested while the Aura is still attached, and its body (OldD060ReinsReturn) runs once
// the Aura is in its owner's graveyard: the controller chooses, not targets (CR 303.4f),
// a creature sharing a type with the dead one as it last existed that the Aura could
// enchant, and the card enters attached to it.
//
// No simplification.
func init() {
	const label = "Reins of the Vinesteed — you may return this card from your graveyard to the battlefield attached to a creature that shares a creature type with that creature"
	effects.Register(effects.Spec{
		OracleID:     "db616096-ce15-4c32-b8ff-0fda4dd3b0de",
		Name:         "Reins of the Vinesteed",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(2, 2)},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WhenEnchantedCreatureDies(label, effects.OldD060ReinsReturn), "Reins of the Vinesteed — return this card to the battlefield attached to a creature that shares a creature type?"),
		},
	})
}
