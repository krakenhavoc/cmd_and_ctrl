package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stamp of Approval — Artifact {3} (Unstable, S82 gap7 f169, #6479):
//
//	"As this artifact enters, choose a watermark.
//	 Creatures you control with the chosen watermark get +1/+1."
//
// The watermark is an as-enters option pick over every watermark Scryfall
// records (effects.F169Watermarks), by name. A creature has a watermark when its
// printing does (game.PrintedFacts.Watermark, S7-10); a token or a copy has none.
// The bonus is a layer 7c static read off the choice, so it follows a creature
// that gains or loses its place and ends if the Stamp leaves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "17482a65-dd29-4405-a48a-d73a48229e01",
		Name:         "Stamp of Approval",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEntersAsking("Stamp of Approval — choose a watermark", effects.F169WatermarkOptions()),
		Static: []game.StaticAbility{{
			Label:    "Creatures you control with the chosen watermark get +1/+1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller && effects.F169ChosenWatermarkIs(target, source)
			},
			Apply: effects.PumpBy(1, 1),
		}},
	})
}
