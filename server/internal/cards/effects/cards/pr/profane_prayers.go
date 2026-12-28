package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Profane Prayers — Sorcery {2}{B}{B} (Onslaught, S82 gap batch d048, #5610):
//
//	"Profane Prayers deals X damage to any target and you gain X life, where X is the
//	 number of Clerics on the battlefield."
//
// X is counted as the spell resolves (CR 608.2h): every Cleric on the battlefield,
// whoever controls it, read through the layered view. A spell whose only target has
// become illegal does nothing at all (CR 608.2b): no damage and no life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6eb427e9-e679-4891-a29e-ea54b1935892",
		Name:         "Profane Prayers",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || !ctx.IsTargetLegal(item.Targets[0]) {
				return nil
			}
			ctx.Game.RecomputeLayersIfStaleLocked()
			cleric := ctx.TextSubtype("Cleric")
			x := effects.CmdrB5CountBattlefield(ctx.Game, item.Controller, func(c game.Card) bool { return c.HasSubtype(cleric) })
			if x <= 0 {
				return nil
			}
			if err := (effects.DealDamage{Source: ctx.Source(), Target: item.Targets[0].ID, Amount: x}).Apply(ctx); err != nil {
				return err
			}
			return effects.GainLife{Amount: x}.Apply(ctx)
		},
	})
}
