package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Animal Boneyard — Enchantment — Aura {2}{W} (Odyssey, S82 gap batch d009, #5613):
//
//	"Enchant land
//	 Enchanted land has \"{T}, Sacrifice a creature: You gain life equal to the
//	 sacrificed creature's toughness.\""
//
// Miren's ability (GainLifeEqualToSacrificedToughness) granted to the enchanted
// land through the grant seam, the way Barbed Field grants its ping. "You" is
// whoever controls the land and activates it.
//
// No simplification.
func init() {
	const text = "{T}, Sacrifice a creature: You gain life equal to the sacrificed creature's toughness."
	effects.Register(effects.Spec{
		OracleID:     "6fa9debf-c60e-432d-86c8-aed16556c532",
		Name:         "Animal Boneyard",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: "animal-boneyard/gain-life",
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
				Cost:    effects.Plus(effects.TapCost(), effects.SacrificeACreature()),
				Effect:  effects.GainLifeEqualToSacrificedToughness,
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached("animal-boneyard/gain-life")},
	})
}
