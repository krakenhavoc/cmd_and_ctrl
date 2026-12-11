package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Silhouette — Instant {1}{U} (Legends, S82 OLD batch 867, #5639):
//
//	"Choose target creature. If a spell or ability that targets that creature
//	 would cause a source to deal damage to that creature this turn, prevent
//	 that damage."
//
// A this-turn shield on the target (CR 615) whose source filter asks that the
// damage be dealt while a spell or ability targeting that creature resolves
// (game.DamageSourceFilter.CausedByTargeting). Combat damage and damage from
// effects that do not target the creature are not prevented.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5a074b0a-3a4d-4c6f-b161-5d1281f6136d",
		Name:         "Silhouette",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PreventDamageFromSource{
				Protect: effects.ShieldTheTarget,
				Filter:  game.DamageSourceFilter{CausedByTargeting: true},
				Label:   "Silhouette — prevent damage from a spell or ability that targets that creature",
			}.Apply(ctx)
		},
	})
}
