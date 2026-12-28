package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ark of Blight — Artifact {2} (Scourge, S82 older-set gap d025, #5608):
//
//	"{3}, {T}, Sacrifice this artifact: Destroy target land."
//
// Army Ants's destruction of a target land, paid by mana, tapping and
// sacrificing the Ark itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4505b07-ac99-4706-88b2-6164389e447c",
		Name:         "Ark of Blight",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}, Sacrifice this artifact: Destroy target land.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPermanent("target land", effects.Land()),
			Effect:  effects.DestroyFirstLegalCardTarget,
		}},
	})
}
