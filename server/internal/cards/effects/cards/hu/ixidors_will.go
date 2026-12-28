package cardshu

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ixidor's Will — Instant {2}{U} (Onslaught, S82 gap batch d046, #5610):
//
//	"Counter target spell unless its controller pays {2} for each Wizard on the
//	 battlefield."
//
// Rune Snag's pay-or-be-countered with the amount counted as this resolves: every
// Wizard on the battlefield, whoever controls it, read through the layered view.
// With no Wizards the cost is {0} and the spell is not countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a84c9507-d054-4770-84f3-5a4b5a01d826",
		Name:         "Ixidor's Will",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			ctx.Game.RecomputeLayersIfStaleLocked()
			wizard := ctx.TextSubtype("Wizard")
			n := effects.CmdrB5CountBattlefield(ctx.Game, ctx.Controller(), func(c game.Card) bool { return c.HasSubtype(wizard) })
			if n <= 0 {
				return nil
			}
			cost := "{" + strconv.Itoa(2*n) + "}"
			return effects.CounterUnlessPaid{
				StackID:  t.ID,
				Cost:     cost,
				Question: "Ixidor's Will — pay " + cost + " or your spell is countered",
			}.Apply(ctx)
		},
	})
}
