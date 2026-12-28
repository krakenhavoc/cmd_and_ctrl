package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Amateur Auteur — Creature — Human {1}{W}, 2/2 (Unstable, S82 gap7 f081, #6479):
//
//	"Sacrifice this creature: Destroy target enchantment."
//
// The sacrifice is the whole cost, so the ability resolves with its source
// already gone and an enchantment that left in response is not destroyed
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38e36eb0-f3a9-42d7-9223-417d23e434fa",
		Name:         "Amateur Auteur",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Destroy target enchantment.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetPermanent("target enchantment", effects.Enchantment()),
			Effect:  effects.DestroyChosenPermanent,
		}},
	})
}
