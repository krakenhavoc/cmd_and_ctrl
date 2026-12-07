package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Royal Assassin Avatar — Vanguard (MTGO Vanguard, hand -2, life +0):
//
//	"At the beginning of your upkeep, you draw a card and you lose 1 life."
//
// Phyrexian Arena's trigger, working from its owner's command zone (CR 902.7,
// ADR 0232): on its owner's upkeep only, the card drawn first and then the
// life lost, as printed. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4696b1ff-b094-4d6a-8eda-ce8406c7e7df",
		Name:         "Royal Assassin Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Royal Assassin Avatar — draw a card, lose 1 life", effects.B36DrawAndLoseOne),
		},
	})
}
