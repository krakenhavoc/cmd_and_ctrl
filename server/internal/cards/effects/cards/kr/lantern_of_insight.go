package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lantern of Insight — Artifact {1} (Fifth Dawn, #5604):
//
//	"Players play with the top card of their libraries revealed.
//	 {T}, Sacrifice this artifact: Target player shuffles."
//
// Wizened Snitches' every-library reveal, and Boggart Forager's shuffle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "e4d9c9c9-90e4-4397-9a88-9457fc6854fa",
		Name:              "Lantern of Insight",
		Completeness:      effects.CompletenessFull,
		LibraryTopVisible: game.LibraryTopRevealedEachPlayer,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this artifact: Target player shuffles.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.S82OldB547TargetPlayerShufflesTheirLibrary,
		}},
	})
}
