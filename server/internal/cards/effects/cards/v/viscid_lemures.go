package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Viscid Lemures — Creature — Spirit {4}{B}, 4/3 (Time Spiral, #5596):
//
//	"{0}: This creature gets -1/-0 and gains swampwalk until end of turn."
//
// Hyalopterous Lemure's shape with swampwalk.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "738d8d1c-4ceb-4115-89e1-1f2149fb4f5f",
		Name:         "Viscid Lemures",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{0}: This creature gets -1/-0 and gains swampwalk until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{0}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.BoostUntilEOT{Target: ctx.Source(), Power: -1, Toughness: 0, Label: "Viscid Lemures — -1/-0 until end of turn"}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: ctx.Source(), Keywords: []string{"swampwalk"}, Label: "Viscid Lemures — swampwalk until end of turn"}.Apply(ctx)
			},
		}},
	})
}
