package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Silver Knight — Creature — Human Knight {W}{W}, 2/2 (Scourge, S82 gap
// batch d029, #5608):
//
//	"First strike, protection from red"
//
// Abbey Gargoyles' printed-keyword shape.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "aa7cd6e6-35a6-4c18-9d66-dc2a95206401",
		Name:            "Silver Knight",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "protection from red"},
	})
}
