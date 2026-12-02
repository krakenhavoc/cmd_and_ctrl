package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Enchantmentize — Enchantment — Aura {3}{U} (Mystery Booster 2 playtest, S82
// gap7 f038, #6479):
//
//	"Enchant creature or enchantment
//	 Enchanted permanent is an enchantment and loses all other card types. (It
//	 still has its abilities, but it's no longer a creature.)"
//
// A layer-4 type change (Darksteel Mutation's shape, no ability removal): the
// enchanted permanent's types are replaced by Enchantment (CR 205.1a) and a
// subtype that fits no remaining card type goes with them (CR 205.3d), while an
// enchantment subtype it already had, an Aura's, stays. It is still a legal
// host, since it is an enchantment.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1ad6624-ec54-48ce-b874-528a62e593a9",
		Name:         "Enchantmentize",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant creature or enchantment", effects.Or(effects.Creature(), effects.Enchantment())),
		Static:       []game.StaticAbility{effects.F038EnchantmentizeTypes()},
	})
}
