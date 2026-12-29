package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fallen Angel Avatar — Vanguard (MTGO Vanguard, hand +0, life -5):
//
//	"Whenever a creature you control dies, target opponent loses 1 life and
//	 you gain 1 life."
//
// A triggered ability of a vanguard, which triggers from its owner's
// command zone (CR 902.7, ADR 0232). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3c06f0f8-c069-4354-bf7e-031c9e50b224",
		Name:         "Fallen Angel Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.Targeting(effects.WheneverACreatureYouControlDies("Fallen Angel Avatar — target opponent loses 1 life, you gain 1",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error { return effects.TargetPlayerLosesLifeYouGain(1)(ctx.Item, ctx) }))),
				effects.TargetPlayer("target opponent", effects.Opponent())), game.Purpose{DeathPayoff: true})),
		},
	})
}
