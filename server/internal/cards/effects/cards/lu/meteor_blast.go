package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Meteor Blast — Sorcery {X}{R}{R}{R} (Commander 2015, #5546):
//
//	"Meteor Blast deals 4 damage to each of X targets."
//
// Crackle with Power's target clause without "up to": TargetAny with
// CountFromX, so the caster names exactly X targets (any target each) and an
// X of 0 names none. Each target still legal as it resolves takes 4 (CR
// 608.2b per slot).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0ba1837b-67a1-40d1-b617-8c94834d02ba",
		Name:         "Meteor Blast",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Targets:      c15MeteorBlastTargets(),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Damage: 4}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.B10DamageEachLegalTarget(ctx, 4)
		},
	})
}

// c15MeteorBlastTargets is "X targets", any target each.
func c15MeteorBlastTargets() *game.TargetSpec {
	spec := effects.TargetAny()
	spec.Label = "X targets"
	spec.CountFromX = true
	return spec
}
