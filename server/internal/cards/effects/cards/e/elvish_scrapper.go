package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish Scrapper — Creature — Elf {G} 1/1 (Eighth Edition, #5607):
//
//	"{G}, {T}, Sacrifice this creature: Destroy target artifact."
//
// The sacrifice is part of the cost, so the Scrapper is gone before the
// ability resolves; the artifact is destroyed only if it is still a legal
// target (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "81b2242b-40c9-475a-a198-28dd348235ec",
		Name:         "Elvish Scrapper",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, {T}, Sacrifice this creature: Destroy target artifact.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.Plus(effects.ManaCost("{G}"), effects.TapCost()), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
			Effect:  effects.DestroyFirstLegalTarget,
		}},
	})
}
