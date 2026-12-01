package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sylvan Advocate — Creature — Elf Druid Ally {1}{G}, 2/3 (Oath of the
// Gatewatch, S82 gap batch c012, #5545):
//
//	"Vigilance
//	 As long as you control six or more lands, this creature and land creatures
//	 you control get +2/+2."
//
// A layer 7c +2/+2 over this creature and the land creatures its controller
// controls, gated on the land count read live on every recompute (Augmenter
// Pugilist's count), so it switches on and off with the sixth land. The
// Advocate gets it once even if it is itself a land creature.
//
// No simplification.
func init() {
	pump := effects.B16Anthem(func(target *game.Card, g *game.Game, source *game.Card) bool {
		if effects.B10LandsControlled(g, source.Controller) < 6 {
			return false
		}
		return target.InstanceID == source.InstanceID || effects.B31LandCreaturesYouControl(target, g, source)
	}, 2, 2)
	pump.Label = "As long as you control six or more lands, this creature and land creatures you control get +2/+2."
	effects.Register(effects.Spec{
		OracleID:        "beaf7a85-426a-4a33-80c8-33ad01614ad3",
		Name:            "Sylvan Advocate",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static:          []game.StaticAbility{pump},
	})
}
