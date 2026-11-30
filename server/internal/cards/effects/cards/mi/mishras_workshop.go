package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mishra's Workshop — Land (Antiquities, S82 OLD batch 889, #5640):
//
//	"{T}: Add {C}{C}{C}. Spend this mana only to cast artifact spells."
//
// One CR 106.6 restriction tag: a cast of an artifact spell. Activating an
// ability of an artifact is not a cast, so that mana is refused there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba284fe6-bb29-455c-8321-9714a0cdc05e",
		Name:         "Mishra's Workshop",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{C}{C}{C}",
			Label:        "{T}: Add {C}{C}{C}. Spend this mana only to cast artifact spells.",
			Restrictions: []string{game.ManaRestrictAnyOf([]string{game.ManaRestrictCast, game.ManaRestrictType("Artifact")})},
		}},
	})
}
