package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Coast Watcher — Creature — Bird Soldier {1}{U}, 1/1 (Scourge, S82 older-set
// gap d026, #5608):
//
//	"Flying, protection from green"
//
// Two printed keywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "02eef375-5166-4b6b-bb17-b38074a6ba53",
		Name:            "Coast Watcher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "protection from green"},
	})
}
