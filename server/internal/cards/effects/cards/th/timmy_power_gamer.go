package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Timmy, Power Gamer — Legendary Creature — Human Gamer {2}{G}{G}, 1/1
// (Unsanctioned, S82 gap batch f049, #6479):
//
//	"{4}: You may put a creature card from your hand onto the battlefield."
//
// Monster Manual's put (the card is put, not cast, and the "may" is a real
// decline), behind a {4} cost with no tap.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c32f282f-c9c6-48f2-b226-f0f9e851c69c",
		Name:         "Timmy, Power Gamer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}: You may put a creature card from your hand onto the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.ManaCost("{4}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutFromHandOntoBattlefield{
					Match:    effects.Creature(),
					Optional: true,
					Label:    "Timmy, Power Gamer — you may put a creature card from your hand onto the battlefield",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
