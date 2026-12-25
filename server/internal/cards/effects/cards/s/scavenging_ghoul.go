package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scavenging Ghoul — Creature — Zombie {3}{B}, 2/2 (Limited Edition Alpha,
// S82 OLD batch 905, #5642):
//
//	"At the beginning of each end step, put a corpse counter on this creature
//	 for each creature that died this turn.
//	 Remove a corpse counter from this creature: Regenerate this creature."
//
// Desolation's every-end-step trigger counting the table's per-turn tally of
// creatures that died (tokens included, CR 700.4), as the trigger resolves. The
// counter is a cost, paid at announce, so a response cannot spend it twice; the
// regeneration shield is the shared one on the Ghoul (CR 701.19a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "68c0c04e-b0d5-4721-83bf-bf18e8b7e680",
		Name:         "Scavenging Ghoul",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, effects.OldB786EachEndStepBegan,
				"Scavenging Ghoul — put a corpse counter on it for each creature that died this turn",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.B11CreaturesDiedThisTurn(g)
					if n <= 0 || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: effects.OldB905CorpseCounter, N: n}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Remove a corpse counter from this creature: Regenerate this creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.RemoveCountersFromThis(effects.OldB905CorpseCounter, 1),
			Effect:  effects.RegenerateThisSource,
		}},
	})
}
