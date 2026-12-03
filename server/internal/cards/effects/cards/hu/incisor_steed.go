package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Incisor Steed — Artifact Creature — Phyrexian Horse {1}{W}, 1/4 (Unknown Event,
// S82 gap7 batch f059, #6479):
//
//	"Vigilance
//	 Corrupted Metalcraft — As long as you control three or more artifacts and an
//	 opponent has three or more poison counters, Incisor Steed gets +3/+0."
//
// Corrupted and metalcraft are ability words with no rules meaning of their own
// (CR 207.2c); the condition is the two read together, re-answered on every layer
// recompute (corrupted is SeedcoreCorrupted, the artifacts a live count of the
// controller's). A layer 7c modification of the source alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "dc25033c-4863-4619-886f-7b9976ae1c7c",
		Name:            "Incisor Steed",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{{
			Label:    "Corrupted Metalcraft — As long as you control three or more artifacts and an opponent has three or more poison counters, this creature gets +3/+0.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: effects.WhileYouHave(func(g *game.Game, you uuid.UUID) bool {
				return effects.CountControlled(g, you, func(c game.Card) bool { return c.IsArtifact() }) >= 3 &&
					effects.SeedcoreCorrupted(g, you, uuid.Nil)
			}, effects.SelfCreature),
			Apply: effects.PumpBy(3, 0),
		}},
	})
}
