package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pteron Ghost — Creature — Dinosaur Spirit {1}{W}, 1/1 (Darksteel, S82 OLD gap
// batch d066, #5605):
//
//	"Flying
//	 Sacrifice this creature: Regenerate target artifact."
//
// Black Poplar Shaman's regeneration shield put on the target as the ability
// resolves (CR 701.19a), with the Ghost's own sacrifice as the cost: it is gone
// before the ability resolves, so the shield goes on an artifact that is still
// on the battlefield (a regeneration shield on a permanent that has left does
// nothing, CR 701.19b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "783c48b8-a760-4334-ac70-557af7802f33",
		Name:            "Pteron Ghost",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Regenerate target artifact.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect:  effects.RegenerateTheTargetPermanent,
		}},
	})
}
