package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lantern Kami — Creature — Spirit {W}, 1/1 (Champions of Kamigawa, #5603):
//
//	"Flying"
//
// A printed keyword and nothing else.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bddb6b9b-5120-48d2-a57f-eb5d46d38cec",
		Name:            "Lantern Kami",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
	})
}
