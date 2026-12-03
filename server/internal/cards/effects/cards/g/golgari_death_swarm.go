package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Golgari Death Swarm — Creature — Bat Fungus Horror {3}{B}{G}, 4/4 (Mystery
// Booster 2 playtest, S82 gap7 f039, #6479):
//
//	"Flying, vigilance"
//
// Two printed keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "51d733e3-bcbd-4c67-98bc-d51ffaf45523",
		Name:            "Golgari Death Swarm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
	})
}
