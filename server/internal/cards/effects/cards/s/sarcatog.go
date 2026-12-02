package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sarcatog — Creature — Atog {1}{B}{R}, 1/2 (Odyssey, S82 gap batch d020,
// #5613):
//
//	"Exile two cards from your graveyard: This creature gets +1/+1 until end of
//	 turn.
//	 Sacrifice an artifact: This creature gets +1/+1 until end of turn."
//
// Two free activations, each its own +1/+1 until end of turn (Atog's shape).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5afc145-1fc3-4d87-b175-0dcd9a81ae7c",
		Name:         "Sarcatog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Exile two cards from your graveyard: This creature gets +1/+1 until end of turn.",
				Cost:    effects.ExileFromGraveyard(2, "two cards", nil),
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Sarcatog — +1/+1"),
			},
			{
				Label:   "Sacrifice an artifact: This creature gets +1/+1 until end of turn.",
				Cost:    effects.SacrificeN(1, "an artifact", effects.Artifact()),
				Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Sarcatog — +1/+1"),
			},
		},
	})
}
