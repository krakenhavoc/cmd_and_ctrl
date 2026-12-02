package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bile Urchin — Creature — Spirit {B}, 1/1 (Betrayers of Kamigawa,
// #5602):
//
//	"Sacrifice this creature: Target player loses 1 life."
//
// Any player, its controller included. Life loss, not damage, so it can't
// be prevented.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d406aa7-636a-45c1-903f-11c2ce2ef3e3",
		Name:         "Bile Urchin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Target player loses 1 life.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.TargetPlayerLosesOneLife,
		}},
	})
}
