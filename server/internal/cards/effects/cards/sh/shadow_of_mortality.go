package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shadow of Mortality — Creature — Avatar {13}{B}{B}, 7/7:
//
//	"If your life total is less than your starting life total, this
//	 spell costs {X} less to cast, where X is the difference."
//
// #746: a self cost modifier. The starting life total is the player's own
// (effects.StartingLifeFor, S8-14).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "45378874-aa51-4bb6-a161-be336c164778",
		Name:         "Shadow of Mortality",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.LifeBelowStartingTotal(),
				"If your life total is less than your starting life total, this spell costs {X} less to cast, where X is the difference."),
		},
	})
}
