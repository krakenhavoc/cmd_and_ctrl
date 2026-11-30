package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Regicide — Instant {B} (Conspiracy: Take the Crown, #5540):
//
//	"Reveal this card as you draft it. The player to your right chooses a
//	 color, you choose another color, then the player to your left
//	 chooses a third color.
//	 Destroy target creature that's one or more of the colors chosen as
//	 you drafted cards named Regicide."
//
// The draft-time line is C2's draft's (internal/draft/conspiracy_colors.go,
// #6102, CR 905.2b): three colours are chosen and noted for the drafter.
// The target must be a creature of at least one colour its caster noted
// for Regicide, checked as it is cast and as it resolves (CR 608.2b).
// Outside a draft no colour was chosen and it has no legal target (#5724's
// blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "db8e3c05-12d6-41f6-8cc7-e64c863fca58",
		Name:         "Regicide",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature that's one or more of the colors chosen as you drafted cards named Regicide", effects.OfAChosenColor("Regicide")),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.DestroyTarget{Target: id}.Apply(ctx)
		},
	})
}
