package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crow Storm — Sorcery {2}{U} (Unstable, S82 gap7 f081, #6479):
//
//	"Create a 1/2 blue Bird creature token with flying named Storm Crow.
//	 Storm (When you cast this spell, copy it for each spell cast before
//	 it this turn.)"
//
// Storm is the shared trigger (CR 702.40a); every copy creates its own
// Storm Crow, the printed token Murmuration makes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7708e07d-21eb-4d90-910a-7cc1d4889b88",
		Name:         "Crow Storm",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered:    []game.TriggeredAbility{effects.Storm()},
		OnResolve: effects.ResolveSteps(effects.CreateToken{
			Template: effects.TokenCard("1/2 blue Bird with flying named Storm Crow"), N: 1}),
	})
}
