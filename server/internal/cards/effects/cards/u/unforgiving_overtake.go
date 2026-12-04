package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unforgiving Overtake — Sorcery {2}{B} (Alchemy: Aetherdrift, S82 GAP7
// f093, #6479):
//
//	"If you weren't the starting player, this spell costs {1} less to cast.
//	 Destroy target creature or Vehicle. Its controller loses 2 life."
//
// The discount is a self cost modifier read off game.StartingSeat; the
// victim's controller is read before the destroy (CR 608.2h), and loses
// the life whether or not the permanent was destroyed (indestructible),
// but not when the spell fizzled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "39d250a0-3605-4372-ad9d-bea7fa9308b0",
		Name:              "Unforgiving Overtake",
		Completeness:      effects.CompletenessFull,
		Purpose:           game.Purpose{Answers: game.AnswerRemove},
		SelfCostModifiers: []game.CostModifier{effects.OldF093NotStartingPlayerCost(1)},
		Targets:           effects.TargetPermanent("target creature or Vehicle", effects.Or(effects.Creature(), effects.HasSubtype("Vehicle"))),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			victim, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			if err := effects.DestroyTheTargetPermanent(item, ctx); err != nil {
				return err
			}
			return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), victim.Controller, -2)
		},
	})
}
