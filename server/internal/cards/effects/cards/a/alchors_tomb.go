package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Alchor's Tomb — Artifact {4} (Legends, S82 OLD b865, #5639):
//
//	"{2}, {T}: Target permanent you control becomes the color of your choice.
//	 (This effect lasts indefinitely.)"
//
// Prismatic Lace's indefinite color change over one color: the target is
// chosen on activation, the color as the ability resolves, and the permanent
// becomes exactly that color (CR 105.3, layer 5) for as long as it stays on
// the battlefield (CR 611.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61473d8e-45f1-4753-918d-04918a466031",
		Name:         "Alchor's Tomb",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Target permanent you control becomes the color of your choice.",
			Purpose: game.Purpose{Answers: game.AnswerProtect},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target permanent you control", effects.YouControl()),
			Effect:  effects.OldB865AlchorsTomb,
		}},
	})
}
