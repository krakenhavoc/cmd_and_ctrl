package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ancestral Tribute — Sorcery {5}{W}{W} (Odyssey, S82 gap batch d009, #5613):
//
//	"You gain 2 life for each card in your graveyard.
//	 Flashback {9}{W}{W}{W}"
//
// The graveyard is counted as the spell resolves; a flashback cast has already
// left the graveyard, so it does not count itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "380ea3b6-8eb4-466a-8680-ce5cfed9b8c4",
		Name:             "Ancestral Tribute",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Answers: game.AnswerValue},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{9}{W}{W}{W}")},
		OnResolve:        effects.OldD009GainTwoPerCardInYourGraveyard,
	})
}
