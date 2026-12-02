package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blightspeaker — Creature — Human Rebel Cleric {1}{B}, 1/1 (Planar Chaos,
// #5595, S82 gap batch d081):
//
//	"{T}: Target player loses 1 life.
//	 {4}, {T}: Search your library for a Rebel permanent card with mana value 3
//	 or less, put it onto the battlefield, then shuffle."
//
// Onyx Goblet's tapped life loss and Ramosian Commander's Rebel search at its
// printed mana value.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d16e52a-a7d0-4850-b49d-99f7978133e4",
		Name:         "Blightspeaker",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Target player loses 1 life.",
				Cost:    effects.TapCost(),
				Targets: effects.TargetPlayer("target player"),
				Effect:  effects.S82OldB512TargetPlayerLosesOne,
			},
			{
				Label:   "{4}, {T}: Search your library for a Rebel permanent card with mana value 3 or less, put it onto the battlefield, then shuffle.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
				Effect: effects.SearchForASubtypePermanentWithManaValueAtMost("Rebel", 3,
					"Blightspeaker — a Rebel permanent card with mana value 3 or less, onto the battlefield"),
			},
		},
	})
}
