package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Klement, Knowledge Acolyte — Legendary Creature — Tiefling Cleric {1}{W}{U}, 3/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Klement, Novice Acolyte (S7-07):
//
//	"Vigilance
//	 When this creature specializes, seek three nonland permanent cards.
//	 Choose one of those cards and shuffle the rest into your library."
//
// The seek (S7-03) puts the three cards into the hand; the controller then
// chooses the one that stays and the other cards go back into the library,
// which is shuffled. With fewer than two cards found there is nothing to
// choose between, and nothing is shuffled away.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3aa9bae0-7cc6-4002-beef-184772f99fb4",
		Name:            "Klement, Knowledge Acolyte",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Klement, Knowledge Acolyte — seek three nonland permanent cards; choose one and shuffle the rest into your library", effects.KlementKnowledgeSeek),
		},
	})
}
