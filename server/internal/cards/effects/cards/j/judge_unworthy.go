package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Judge Unworthy — Instant {1}{W} (Future Sight, S82, #5594):
//
//	"Choose target attacking or blocking creature. Scry 3, then reveal the top
//	 card of your library. Judge Unworthy deals damage equal to that card's mana
//	 value to that creature."
//
// The scry's continuation (Scry.ThenTail, carrying the spell as data so the
// target is still read at resolution, CR 608.2b) reveals the top card the scry
// left there and deals damage equal to its mana value; an empty library
// reveals nothing and deals none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9d687287-7b3f-48c8-b5df-0d7550b9ad66",
		Name:         "Judge Unworthy",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
		Purpose:      game.Purpose{Scry: 3, Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Scry{N: 3, ThenTail: ctx.ItemTail(effects.OldD088JudgeUnworthyDamage)}.Apply(ctx)
		},
	})
}
