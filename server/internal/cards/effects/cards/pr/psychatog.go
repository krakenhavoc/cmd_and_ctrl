package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psychatog — Creature — Atog {1}{U}{B}, 1/2 (Odyssey, S82 gap batch d019,
// #5613):
//
//	"Discard a card: This creature gets +1/+1 until end of turn.
//	 Exile two cards from your graveyard: This creature gets +1/+1 until end of
//	 turn."
//
// Two free activations whose costs are chosen at announce (CR 602.2b): one
// discards a card, the other exiles two cards from the graveyard.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d7c4da85-d1a5-4a27-812d-65d8ee1494dd",
		Name:         "Psychatog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Discard a card: This creature gets +1/+1 until end of turn.",
				Cost:    effects.DiscardACard(),
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Psychatog — +1/+1"),
			},
			{
				Label:   "Exile two cards from your graveyard: This creature gets +1/+1 until end of turn.",
				Cost:    effects.ExileFromGraveyard(2, "two cards", nil),
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: 1}},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Psychatog — +1/+1"),
			},
		},
	})
}
