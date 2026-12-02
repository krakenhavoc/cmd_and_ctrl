package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Candles of Leng — Artifact {2} (Time Spiral, S82 OLD gap batch d093,
// #5596):
//
//	"{4}, {T}: Reveal the top card of your library. If it has the same name as
//	 a card in your graveyard, put it into your graveyard. Otherwise, draw a
//	 card."
//
// The reveal is not a draw, and the match is read as the card is revealed
// against your own graveyard only. A matching card is put into the graveyard
// as a plain zone change, not a mill (game.PutFromLibraryIntoGraveyardForEffect).
// Otherwise the controller draws the top card, which is the one revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a12ac37d-02b8-4b6c-9595-74c42cfecb0a",
		Name:         "Candles of Leng",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}: Reveal the top card of your library. If it has the same name as a card in your graveyard, put it into your graveyard. Otherwise, draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Effect:  effects.OldD093CandlesOfLeng,
		}},
	})
}
