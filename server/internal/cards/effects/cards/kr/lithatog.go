package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lithatog — Creature — Atog {1}{R}{G}, 1/2 (Odyssey, S82 gap batch d016, #5613):
//
//	"Sacrifice an artifact: This creature gets +1/+1 until end of turn.
//	 Sacrifice a land: This creature gets +1/+1 until end of turn."
//
// Two rows, each a sacrifice cost paid as the ability is activated (CR 602.2b)
// and a +1/+1 until end of turn on the Lithatog itself. The Lithatog may
// sacrifice itself if it is an artifact (it is not), and may sacrifice any number
// of times, each a separate activation.
//
// No simplification.
func init() {
	row := func(label string, cost game.AbilityCost) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   label,
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    cost,
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Lithatog — +1/+1 until end of turn"),
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "4c08b7e3-ebac-485d-9e79-fcc2599e219b",
		Name:         "Lithatog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			row("Sacrifice an artifact: This creature gets +1/+1 until end of turn.", effects.SacrificeN(1, "an artifact", effects.Artifact())),
			row("Sacrifice a land: This creature gets +1/+1 until end of turn.", effects.B08SacrificeALand()),
		},
	})
}
