package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Guardian of the Guildpact — Creature — Spirit {3}{W}, 2/3 (Dissension, S82 OLD
// gap d071, #5598):
//
//	"Protection from monocolored"
//
// The printed keyword in the closed protection grammar (ProtectionQualityMonocolored,
// CR 702.16): the creature can't be damaged, enchanted or equipped, blocked, or
// targeted by a source with exactly one colour.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "20822aa7-5f84-442d-add3-b56167e6eb38",
		Name:            "Guardian of the Guildpact",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from monocolored"},
	})
}
