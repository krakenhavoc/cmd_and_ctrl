package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Demonic Hordes — Creature — Demon {3}{B}{B}{B}, 5/5 (Limited Edition Alpha,
// S82 OLD batch 905, #5642):
//
//	"{T}: Destroy target land.
//	 At the beginning of your upkeep, unless you pay {B}{B}{B}, tap this
//	 creature and sacrifice a land of an opponent's choice."
//
// The activated ability is a plain tap-to-destroy on a land target. The upkeep
// clause is the shared pay-or-else (OldB905DemonicHordesUpkeep): not paying
// taps the Hordes, then the controller chooses an opponent, who picks which of
// the controller's lands is sacrificed (it is not a target).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2847c8a0-f6aa-4e4a-a7b8-fc116436a264",
		Name:         "Demonic Hordes",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Destroy target land.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true, Lands: 1},
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyTheTargetPermanent(item, effects.NewContext(g, item))
			},
		}},
		Triggered: []game.TriggeredAbility{effects.OldB905DemonicHordesUpkeep()},
	})
}
