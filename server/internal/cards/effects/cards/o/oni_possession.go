package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oni Possession — Enchantment — Aura {2}{B} (Champions of Kamigawa, S82 OLD gap
// batch d115, #5603):
//
//	"Enchant creature
//	 At the beginning of your upkeep, sacrifice a creature.
//	 Enchanted creature gets +3/+3 and has trample.
//	 Enchanted creature is a Demon Spirit."
//
// Vampiric Embrace's pump and keyword grant, Fog on the Barrow-Downs' layer 4
// creature-type replacement (CR 205.1a: the enchanted creature keeps its card types
// and loses its creature subtypes), and Abhorrent Overlord's upkeep sacrifice: any
// creature you control, the enchanted one included, chosen as the trigger resolves.
//
// No simplification.
func init() {
	const label = "Oni Possession — sacrifice a creature"
	effects.Register(effects.Spec{
		OracleID:     "df059974-2cf4-471e-a1e6-17d053113062",
		Name:         "Oni Possession",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.PumpAttached(3, 3),
			effects.GrantToAttached("trample"),
			effects.SetAttachedCreatureTypes("Demon", "Spirit"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				g.PlayerSacrificesForEffect(item.SourceCardID, item.Controller, effects.SacrificeSpec("a creature", effects.Creature()), label)
				return nil
			}),
		},
	})
}
