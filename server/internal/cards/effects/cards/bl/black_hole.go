package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Black Hole — {3}{B} Sorcery (Unfinity, S82 #6479):
//
//	"Destroy target creature and up to X other target creatures, where X is the
//	 number of Attractions you've visited this turn."
//
// Two clauses: the one creature, and up to X others (Distinct: the same object
// can't fill both words), X read once as the spell is announced (CR 601.2b;
// TargetSpec.MaxFrom), counting each Attraction once however often it was
// visited. Each target is destroyed as it resolves if it is still a legal
// target (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "25783439-9b22-4882-a7c2-e0b1fc2f7ec6",
		Name:         "Black Hole",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetCreature("target creature"),
			blackHoleOthers(),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

func blackHoleOthers() *game.TargetSpec {
	spec := effects.Distinct(effects.TargetCreature("up to X other target creatures, where X is the number of Attractions you've visited this turn")).WithCount(0, 0)
	spec.MaxFrom = effects.AttractionsVisitedThisTurnOnAnnounce
	return spec
}
