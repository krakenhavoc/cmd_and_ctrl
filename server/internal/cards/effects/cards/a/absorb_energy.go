package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Absorb Energy — Instant {1}{U}{U} (Alchemy: Innistrad, S82 GAP8 g005,
// #6479):
//
//	"Counter target spell. Cards in your hand that share a card type with
//	 that spell perpetually gain "This spell costs {1} less to cast.""
//
// The spell's card types are read as Absorb Energy resolves, before the
// counter moves it (CR 608.2h), so a spell that can't be countered still
// gives its types. The reduction is S7-04's perpetual cost change.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3010f11c-8ee1-4854-96d2-ae33ea3fe4e8",
		Name:         "Absorb Energy",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			spell, ok := ctx.Game.LookupCardForEffect(item.Targets[0].ID)
			if err := (effects.CounterTarget{StackID: item.Targets[0].ID}).Apply(ctx); err != nil {
				return err
			}
			if !ok {
				return nil
			}
			return effects.Gap8HandCardsPerpetuallyCostLess(ctx, ctx.Controller(), effects.SeekShareCardType(spell), 1)
		},
	})
}
