package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fowl Play — Enchantment — Aura {2}{U} (Unglued, gap7 f047, #6479):
//
//	"Enchant creature
//	 Enchanted creature loses all abilities and is a Bird creature with base
//	 power and toughness 1/1."
//
// Frogify's shape without the colour: one effect across three layers
// (CR 613.6) — layer 4 sets its card types to creature alone and its
// subtypes to Bird alone (supertypes stay, CR 205.1a), layer 6 removes every
// ability, layer 7b sets base power and toughness 1/1 so counters and pumps
// still apply on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2ef4dfcf-7a53-49bc-aa19-f2796ebac3ae",
		Name:         "Fowl Play",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			effects.SetAttachedTypes([]string{"Creature"}, []string{"Bird"}),
			effects.LoseAllAbilities(),
			effects.SetAttachedBasePT(1, 1),
		},
	})
}
