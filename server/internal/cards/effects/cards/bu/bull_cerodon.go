package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bull Cerodon — Creature — Beast {4}{R}{W}, 5/5 (Alara, #5588):
//
//	"Vigilance, haste"
//
// Vigilance and haste are engine keywords carried as printed data: attacking
// doesn't cause it to tap (CR 702.20b) and it can attack and use {T}
// abilities the turn it enters (CR 702.10b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "363f5ed8-a7a0-4cde-b09d-9baa26bad347",
		Name:            "Bull Cerodon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "haste"},
	})
}
