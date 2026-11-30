package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jovial Evil — Sorcery {2}{B} (Legends, S82 OLD batch 867, #5639):
//
//	"Jovial Evil deals X damage to target opponent, where X is twice the
//	 number of white creatures that player controls."
//
// X is counted as the spell resolves, through the layered colours; the spell
// is the damage's source.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "274c5367-f02e-44a0-be8a-5ed03c831bda",
		Name:         "Jovial Evil",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve:    effects.OldB867JovialEvil,
	})
}
