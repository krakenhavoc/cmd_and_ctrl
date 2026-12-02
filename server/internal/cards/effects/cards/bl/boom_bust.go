package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Boom // Bust — Sorcery // Sorcery, split {1}{R} // {5}{R} (Planar Chaos,
// #5595, S82 gap batch d081):
//
//	Boom: "Destroy target land you control and target land you don't control."
//	Bust: "Destroy all lands."
//
// A split card registers its halves as faces: Boom under the bare oracle ID,
// Bust under "<oracle>#1". Boom's two clauses are Spiteful Blow's pair, each
// re-judged at resolution (CR 608.2b) so a land that left is skipped while the
// other is still destroyed; Bust is Armageddon.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "514fdac0-95f4-4034-b891-283fe0fb6da6",
		Name:         "Boom",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetPermanent("target land you control", effects.Land(), effects.YouControl()),
			effects.TargetPermanent("target land you don't control", effects.Land(), effects.OpponentControls()),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyClauseTargets(ctx, 2)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "514fdac0-95f4-4034-b891-283fe0fb6da6#1",
		Name:         "Bust",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: effects.Land()}.Apply(ctx)
		},
	})
}
