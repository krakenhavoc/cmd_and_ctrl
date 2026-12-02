package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sokenzan Bruiser — Creature — Ogre Warrior {4}{R}, 3/3 (Champions of
// Kamigawa, #5603): "Mountainwalk".
func init() {
	effects.Register(effects.Spec{
		OracleID:        "934d42b2-5dca-4a29-82d3-6778796178d9",
		Name:            "Sokenzan Bruiser",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"mountainwalk"},
	})
}
