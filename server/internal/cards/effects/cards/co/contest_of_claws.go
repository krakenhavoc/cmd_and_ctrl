package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Contest of Claws — Sorcery {1}{G}:
//
//	"Target creature you control deals damage equal to its power to
//	 another target creature. If excess damage was dealt this way,
//	 discover X, where X is that excess damage."
//
// Bite Down's shape with Hell to Pay's arithmetic. Excess damage is
// the engine's (CR 120.10, DamageWithExcessFrom). No excess, or a target gone,
// discovers nothing. Discover is ADR 0099's (game/discover.go).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e30d5114-40d7-4dc5-8067-9c5e9625e097",
		Name:         "Contest of Claws",
		Completeness: effects.CompletenessFull,
		Discovers:    true,
		// #7099: the biter's damage is priced; the discover is not.
		Purpose: effects.BitePurpose(),
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.Distinct(effects.TargetCreature("another target creature")),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			biter, ok := ctx.ClauseTarget(0)
			if !ok || biter.Kind != game.TargetCard {
				return nil
			}
			victim, ok := ctx.ClauseTarget(1)
			if !ok || victim.Kind != game.TargetCard {
				return nil
			}
			attacker, ok := ctx.Game.LookupCardForEffect(biter.ID)
			if !ok {
				return nil
			}
			excess, err := effects.DamageWithExcessFrom(ctx, biter.ID, victim.ID, attacker.CurrentPower())
			if err != nil || excess <= 0 {
				return err
			}
			return effects.Discover{N: excess}.Apply(ctx)
		},
	})
}
