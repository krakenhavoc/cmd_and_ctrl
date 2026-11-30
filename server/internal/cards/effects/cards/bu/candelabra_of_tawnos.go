package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Candelabra of Tawnos — Artifact {1} (Antiquities, S82 OLD batch 884, #5640):
//
//	"{X}, {T}: Untap X target lands."
//
// Magus of the Candelabra's ability: the target clause is exactly X lands
// (CountFromX), announced with the activation (CR 602.2b) and chosen as it goes
// on the stack, and each one still legal as it resolves is untapped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7c7bffa-442d-4ba5-b778-ad394c192f27",
		Name:         "Candelabra of Tawnos",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: Untap X target lands.",
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Targets: effects.OldB884XTargetLands(),
			Effect:  effects.UntapEachLegalTarget,
		}},
	})
}
