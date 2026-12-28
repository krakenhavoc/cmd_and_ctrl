package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Savaen Elves — Creature — Elf {G}, 1/1 (The Dark, S82 OLD b862, #5638):
//
//	"{G}{G}, {T}: Destroy target Aura attached to a land."
//
// Miracle Worker's Aura target with a land as the host, whoever controls
// the land or the Aura.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "330e109c-1885-4946-9edc-895408519b3d",
		Name:         "Savaen Elves",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}, {T}: Destroy target Aura attached to a land.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
			Cost:    effects.Plus(effects.ManaCost("{G}{G}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target Aura attached to a land",
				effects.S82OldB862AuraAttachedTo(func(_ uuid.UUID, h game.Card) bool { return h.IsLand() })),
			Effect: effects.S82OldB862DestroyTheTarget,
		}},
	})
}
