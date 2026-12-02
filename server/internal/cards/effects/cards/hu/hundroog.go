package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hundroog — Creature — Beast {6}{G}, 4/7 (Legions, S82 OLD gap batch d034,
// #5609):
//
//	"Cycling {3} ({3}, Discard this card: Draw a card.)"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ade82acb-80c0-4033-aa02-4fa3d69aad69",
		Name:         "Hundroog",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{3}")},
	})
}
