package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Giant Slug — Creature — Slug {1}{B}, 1/1 (Legends, S82 OLD b865, #5639):
//
//	"{5}: At the beginning of your next upkeep, choose a basic land type. This
//	 creature gains landwalk of the chosen type until the end of that turn."
//
// Each activation files one delayed trigger for its controller's next upkeep
// (CR 603.7); the type is chosen as that trigger resolves and the landwalk
// lasts to that turn's cleanup. A Slug that has left, or come back as a new
// object, gains nothing (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1ce7f356-1f9b-44dc-9b05-f7b1ecc5d755",
		Name:         "Giant Slug",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}: At the beginning of your next upkeep, choose a basic land type. This creature gains landwalk of the chosen type until the end of that turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.ManaCost("{5}"),
			Effect:  effects.OldB865GiantSlug,
		}},
	})
}
