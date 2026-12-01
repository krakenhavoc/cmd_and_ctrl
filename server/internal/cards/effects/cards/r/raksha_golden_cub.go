package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raksha Golden Cub — Legendary Creature — Cat Soldier {5}{W}{W}, 3/4
// (Commander 2017, S82 gap batch c009, #5533):
//
//	"Vigilance
//	 As long as Raksha Golden Cub is equipped, Cat creatures you control get
//	 +2/+2 and have double strike."
//
// Two layered statics over the Cats the controller controls (effective
// subtypes, so a changeling counts; Kor Blademaster's read), both gated on
// Raksha having an Equipment attached, read live (CR 301.5), so they follow
// an attach or an unattach. Raksha is a Cat itself.
//
// No simplification.
func init() {
	catsWhileEquipped := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller &&
			target.HasSubtype(source.TextSubtype("Cat")) && effects.IsEquippedCreature(g, *source)
	}
	pump := effects.B16Anthem(catsWhileEquipped, 2, 2)
	pump.Label = "As long as Raksha Golden Cub is equipped, Cat creatures you control get +2/+2."
	grant := effects.KeywordGrant(catsWhileEquipped, "double strike")
	grant.Label = "As long as Raksha Golden Cub is equipped, Cat creatures you control have double strike."
	effects.Register(effects.Spec{
		OracleID:        "a3c672b8-9c7d-47cc-877b-580904c6d72b",
		Name:            "Raksha Golden Cub",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static:          []game.StaticAbility{pump, grant},
	})
}
