package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stand Together — Instant {3}{G}{G} (Darksteel, S82 OLD gap batch d067, #5605):
//
//	"Put two +1/+1 counters on target creature and two +1/+1 counters on another
//	 target creature."
//
// Two clauses, the second Distinct from the first, each judged on its own at
// announce and again as the spell resolves (CR 608.2b): a creature that has left
// gets nothing and the other still gets its counters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "54bfd255-cce6-4c67-8a18-2bc01400f4b6",
		Name:         "Stand Together",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Targets: effects.Clauses(
			effects.Beneficial(effects.TargetCreature("target creature")),
			effects.Distinct(effects.Beneficial(effects.TargetCreature("another target creature"))),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 2}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
