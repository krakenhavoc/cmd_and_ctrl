package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Energy Tap — Sorcery {U} (Legends, S82 OLD batch 882, #5639):
//
//	"Tap target untapped creature you control. If you do, add an amount of {C}
//	 equal to that creature's mana value."
//
// The target is chosen untapped and judged again as the spell resolves (CR
// 608.2b); it is tapped by the spell (so a tapped-by trigger sees the caster)
// and only then is the colourless mana added, as many as its mana value.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "106ae855-574b-411d-8689-cbb9eeb4f602",
		Name:         "Energy Tap",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target untapped creature you control", effects.Untapped(), effects.YouControl()),
		OnResolve:    effects.OldB882EnergyTap,
	})
}
