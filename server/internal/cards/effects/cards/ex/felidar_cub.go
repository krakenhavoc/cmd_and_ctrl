package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Felidar Cub — Creature — Cat Beast {1}{W}, 2/2 (Foundations, #4465):
//
//	"Sacrifice this creature: Destroy target enchantment."
//
// Ronom Unicorn's ability: the sacrifice is paid at announce, so the Cub
// is gone before the destruction resolves; the target is checked again as
// it resolves (CR 608.2b), and an indestructible enchantment survives.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cae60cf8-cd64-4595-a4dd-946694cf2bb1",
		Name:         "Felidar Cub",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Destroy target enchantment.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetPermanent("target enchantment", effects.Enchantment()),
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}
