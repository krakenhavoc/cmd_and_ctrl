package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Burrows — Land (Onslaught):
//
//	"{T}: Add {C}.
//	 {1}{R}, {T}: Target Goblin creature gets +2/+0 until end of turn."
//
// Daru Encampment's shape: the colorless mana ability and a tap-and-pay
// pump aimed at one creature type.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "ad65bb8e-57de-49f3-ba7c-be62cf3fe3df",
		Name:          "Goblin Burrows",
		Completeness:  effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{effects.TapForColorless()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, {T}: Target Goblin creature gets +2/+0 until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 0)),
			Cost:    game.AbilityCost{Mana: "{1}{R}", Tap: true},
			Targets: effects.TargetCreature("target Goblin creature", effects.OfCreatureType("Goblin")),
			Effect:  effects.BoostTargetUntilEOT("Goblin Burrows — +2/+0 until end of turn", 2, 0),
		}},
	})
}
