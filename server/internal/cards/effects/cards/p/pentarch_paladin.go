package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pentarch Paladin — Creature — Human Knight {2}{W}{W}{W}, 3/3 (Time Spiral,
// #5596):
//
//	"Flanking
//	 As this creature enters, choose a color.
//	 {W}{W}, {T}: Destroy target permanent of the chosen color."
//
// Flanking is the engine keyword (CR 702.25). The colour is an as-enters choice
// (ChooseColorAsEnters) written onto the permanent, and the target clause reads
// it as the ability is put on the stack and again as it resolves
// (OfTheChosenColor, OfSourcesChosenColor): the Paladin as it last existed if it
// has left, a colourless permanent is never a target, and no colour chosen yet
// admits nothing. A permanent of the chosen colour is destroyed normally, so
// indestructible and regeneration apply.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f27f91fb-009a-4cbd-858e-15db88b65b9f",
		Name:            "Pentarch Paladin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordFlanking},
		AsEnters:        effects.ChooseColorAsEnters(game.ColorForFilter, "Pentarch Paladin"),
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}{W}, {T}: Destroy target permanent of the chosen color.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.ManaCost("{W}{W}"), effects.TapCost()),
			Targets: effects.OfTheChosenColor(effects.TargetPermanent("target permanent of the chosen color")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyTheTargetPermanent(item, effects.NewContext(g, item))
			},
		}},
	})
}
