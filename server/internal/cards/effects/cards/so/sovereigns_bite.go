package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sovereign's Bite — Sorcery {1}{B} (Core Set 2019, #5527):
//
//	"Target player loses 3 life and you gain 3 life."
//
// Soul Feast's text with 3 life: the shared
// targetPlayerLosesLifeYouGain.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "13718d93-fe46-4a18-a511-88649ef1c9de",
		Name:         "Sovereign's Bite",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{LifeGain: 3, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, LifeLoss: 3})},
		OnResolve:    effects.TargetPlayerLosesLifeYouGain(3),
	})
}
