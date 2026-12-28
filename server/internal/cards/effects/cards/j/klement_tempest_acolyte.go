package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Klement, Tempest Acolyte — Legendary Creature — Tiefling Cleric {1}{R}{W}, 2/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f087, #6479):
//
//	"Double strike
//	 Whenever Klement, Tempest Acolyte is dealt damage, it deals that much damage
//	 to any target."
//
// Boros Reckoner's reflection: the trigger waits for the damage to finish and
// reflects the TOTAL Klement was dealt (CR 120.3, CR 510.2), from Klement, even
// if it died to it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7108939e-521f-4a1a-b148-d83e38708a6a",
		Name:            "Klement, Tempest Acolyte",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.Cmdr2B08EnrageTrigger("Klement, Tempest Acolyte — it deals that much damage to any target", effects.DamagedCreatureReflectsChosenAmount),
				effects.TargetAny()), effects.ForTargets(effects.ThatMuchDamageToTarget(0))), // #9418
		},
	})
}
