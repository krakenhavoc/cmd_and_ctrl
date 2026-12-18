package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Trostani's Judgment — Instant {5}{W}:
//
//	"Exile target creature, then populate. (Create a token that's a
//	 copy of a creature token you control.)"
//
// The populate is the exile's continuation, not the next line: the
// exile opens the CR 614 replacement window and may stop to ask, and
// the populate must see the board after the creature has left (so
// exiling your own token does not leave it as a candidate). If the
// target is gone by resolution the spell does nothing at all
// (CR 608.2b), populate included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97cf544e-ffbf-4730-8cd2-4f1d5be933f2",
		Name:         "Trostani's Judgment",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker, RemovesByExile: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			return effects.ExileTarget{
				Target:   item.Targets[0].ID,
				ThenTail: ctx.ItemTail(trostanisJudgmentExiled),
			}.Apply(ctx)
		},
	})
}

// trostanisJudgmentExiled is the clause after the exile (#4253 slice 9).
var trostanisJudgmentExiled = effects.CardTail("trostanis-judgment/after-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	c := ctx

	return effects.Populate{}.Apply(c)
})
