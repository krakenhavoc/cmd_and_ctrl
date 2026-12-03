package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Zephyr Gull — Creature — Bird {U}, 1/1 (Arena Beta, S82 gap7 f084, #6479):
//
//	"Flying"
//
// Keyword only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "22936eb4-8712-4ba7-94da-e124487acda8",
		Name:            "Zephyr Gull",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
	})
}
