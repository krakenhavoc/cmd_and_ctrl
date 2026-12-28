package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riot Control — Instant {2}{W}:
//
//	"You gain 1 life for each creature your opponents control. Prevent
//	 all damage that would be dealt to you this turn."
//
// ADR 0108 §7, Delivery PR 7 (#1904): the life is counted as the spell
// resolves, then the not-one-use shield protects you, from every source,
// for the rest of the turn.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a189e20f-1072-4608-9e50-da2a9d7a7ee3",
		Name:         "Riot Control",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyDamageToYou: true}, // #4734 slice 6
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			// The shield waits for a prompt the life gain asks (CR 608.2c, #4155).
			effects.Instruction(func(ctx *effects.Context) error {
				ctx.Game.RecomputeLayersIfStaleLocked()
				n := 0
				for _, c := range ctx.Game.BattlefieldCardsForEffect() {
					if !ctx.Game.SeesForEffect(ctx.Controller(), &c) {
						continue
					}
					if c.IsCreature() && ctx.Game.IsOpponent(ctx.Controller(), c.Controller) {
						n++
					}
				}
				return effects.GainLife{Amount: n}.Apply(ctx)
			}),
			effects.PreventDamageFromSource{Protect: effects.ShieldYou},
		),
	})
}
