package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rabid Wombat — Creature — Wombat {2}{G}{G}, 0/1 (Legends, S82 OLD batch 872):
//
//	"Vigilance
//	 This creature gets +2/+2 for each Aura attached to it."
//
// Vigilance rides PrintedKeywords. The pump counts the Auras attached to it, whoever
// controls them, on every recompute (a layer 7c modify).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c886eeb5-f86f-48c8-9adb-af13015972b1",
		Name:            "Rabid Wombat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{
			effects.OldB872PumpPerAttachedAura(2, 2, "This creature gets +2/+2 for each Aura attached to it."),
		},
	})
}
