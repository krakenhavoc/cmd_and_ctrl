package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Chronologist — Creature — Human Wizard {3}{U}{U}, 1/3 (Onslaught, S82, #5610):
//
//	"{U}, Sacrifice this creature: Untap all creatures of the creature type
//	 of your choice."
//
// The type is chosen as the ability resolves (#2382), by its controller,
// after the Chronologist is already gone; every creature of that type,
// whoever controls it, untaps (a changeling is of every type).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e1c6e606-c4e4-4067-8cb9-46753785dfeb",
		Name:         "Riptide Chronologist",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Sacrifice this creature: Untap all creatures of the creature type of your choice.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Riptide Chronologist — choose a creature type",
					effects.NewContext(g, item).ItemTail(riptideChronologistTypeChosen))
				return nil
			},
		}},
	})
}

// riptideChronologistTypeChosen untaps every creature of the chosen type.
// An on-disk key: never renamed, never reused.
var riptideChronologistTypeChosen = effects.CreatureTypeChosen("then/s82-old-d049-riptide-chronologist-untap", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	return effects.UntapEach(ctx, effects.CreaturesOfTypeAnyone(ctx.Game, t))
})
