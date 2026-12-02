package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Searing Flesh — Sorcery {6}{R} (Onslaught, S82, #5610):
//
//	"Searing Flesh deals 7 damage to target opponent or planeswalker."
//
// Aether Charge's target (an opponent or a planeswalker) with the plain
// damage step; nothing else on it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9cb5ae8-5594-46c4-9b77-4f9c6402bcd2",
		Name:         "Searing Flesh",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetOpponentOrPlaneswalker(),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 7)),
		OnResolve:    effects.DamageToFirstTargetStep(7),
	})
}
