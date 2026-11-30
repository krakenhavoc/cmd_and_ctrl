package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Clockwork Avian — Artifact Creature — Bird {5}, 0/4 (Antiquities, S82 OLD b886, #5640):
//
//	"Flying
//	 This creature enters with four +1/+0 counters on it.
//	 At end of combat, if this creature attacked or blocked this combat, remove a +1/+0 counter from
//	 it.
//	 {X}, {T}: Put up to X +1/+0 counters on this creature. This ability can't cause the total number
//	 of +1/+0 counters on this creature to be greater than four. Activate only during your upkeep."
//
// Clockwork Steed's shared body (OldB822ClockworkSpec) without its block bar, with flying printed.
//
// No simplification.
func init() {
	spec := effects.OldB822ClockworkSpec("3d5b71d4-ed5e-4c6d-be70-bebbb1475257", "Clockwork Avian", effects.And(effects.Artifact(), effects.Creature()), "")
	spec.BlockRules = nil
	spec.PrintedKeywords = []string{"flying"}
	effects.Register(spec)
}
