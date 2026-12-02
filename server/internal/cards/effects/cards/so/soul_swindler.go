package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Swindler — Creature — Demon Employee {4}{B}, 5/3 (Unfinity):
//
//	"As long as you've visited an Attraction this turn, this creature
//	 has indestructible.
//	 When this creature enters, open an Attraction."
//
// The first is a layer 6 grant gated on the turn's visits (the log of
// EventVisitAttraction, cleared as the turn ends); the second is the
// Employees' open (ADR 0207).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52d90fc8-bd72-432b-a6f8-d4bf6398c50d",
		Name:         "Soul Swindler",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.SelfKeywordWhileYouveVisitedAnAttractionThisTurn("indestructible")},
		Triggered:    []game.TriggeredAbility{effects.WhenThisEntersOpenAnAttraction("Soul Swindler")},
	})
}
