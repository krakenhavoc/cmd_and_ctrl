package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patient Zero — Creature — Zombie {1}{B}, 2/2 (Alchemy: Innistrad, S82 GAP7
// f097, #6479):
//
//	"Lifelink
//	 Damage isn't removed from creatures your opponents control during
//	 cleanup steps."
//
// Spec.OpponentsCreaturesKeepDamageThroughCleanup: CR 514.2's sweep skips each
// creature controlled by an opponent of Patient Zero's controller while Patient
// Zero keeps its abilities; the damage stays ordinary marked damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d53ce3fd-5929-448b-90b4-ed90b3a9ca75",
		Name:            "Patient Zero",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		OpponentsCreaturesKeepDamageThroughCleanup: true,
	})
}
