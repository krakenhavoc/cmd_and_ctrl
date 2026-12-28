package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Visara the Dreadful — Legendary Creature — Gorgon {3}{B}{B}{B}, 5/5
// (Eternal Masters, S82 gap batch c011, #5542):
//
//	"Flying
//	 {T}: Destroy target creature. It can't be regenerated."
//
// Terminate's no-regeneration destroy (DestroyTheTargetPermanentNoRegen) as a
// tap ability; the target is re-checked as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "79b999bc-2d4b-41e1-b64e-f0c080a9a2c5",
		Name:            "Visara the Dreadful",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Destroy target creature. It can't be regenerated.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DestroyTheTargetPermanentNoRegen(item, effects.NewContext(g, item))
			},
		}},
	})
}
