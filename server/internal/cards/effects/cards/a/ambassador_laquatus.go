package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ambassador Laquatus — Legendary Creature — Merfolk Wizard {1}{U}{U}, 1/3
// (Torment, S82 gap d001, #5612):
//
//	"{3}: Target player mills three cards."
//
// Millstone's activated mill with a mana cost and no {T}, so it can be
// activated any number of times.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2df8f253-1d3c-4b1f-8549-93fb90623474",
		Name:         "Ambassador Laquatus",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Target player mills three cards.",
			Purpose: game.Purpose{TargetMills: 3},
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.B31MillChosenPlayer(3),
		}},
	})
}
