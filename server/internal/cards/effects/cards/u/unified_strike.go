package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unified Strike — Instant {W} (Onslaught, #5610):
//
//	"Exile target attacking creature if its power is less than or equal to the
//	 number of Soldiers on the battlefield."
//
// The target is any attacking creature. Its power and the Soldier count are
// both read as the spell resolves (CR 608.2c), so a Soldier that died or a
// pump in response changes the answer; a target that is no longer legal
// fizzles (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4649991c-4f2c-49c8-9e18-d0ae36328553",
		Name:         "Unified Strike",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target attacking creature", effects.IsAttackingCreature()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			c, ok := effects.BattlefieldCardForEffect(ctx.Game, id)
			if !ok || c.CurrentPower() > effects.OldD053CountOnBattlefield(ctx.Game, ctx.Controller(), ctx.TextSubtype("Soldier")) {
				return nil
			}
			return effects.ExileTarget{Target: id}.Apply(ctx)
		},
	})
}
