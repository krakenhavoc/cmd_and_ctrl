package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flickering Spirit — Creature — Spirit {3}{W}, 2/2 (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"Flying
//	 {3}{W}: Exile this creature, then return it to the battlefield under its
//	 owner's control."
//
// Aethergeode Miner's blink of its own source (the Flicker primitive): the
// Spirit returns at once as a new object (CR 400.7), and an ability that
// resolves after it has already left does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ee679e57-4f0b-4ad4-9bfd-f331f4a5fba5",
		Name:            "Flickering Spirit",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{W}: Exile this creature, then return it to the battlefield under its owner's control.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true, SurviveBlinksSelf: true}, // #8241: back before a sweep resolves
			Cost:    effects.ManaCost("{3}{W}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.Flicker{Target: ctx.Source()}.Apply(ctx)
			},
		}},
	})
}
