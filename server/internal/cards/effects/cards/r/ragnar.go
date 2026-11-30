package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ragnar — Legendary Creature — Human Cleric {G}{W}{U}, 2/2 (Legends, S82 OLD
// b865, #5639):
//
//	"{G}{W}{U}, {T}: Regenerate target creature."
//
// Herbal Poultice's row (LrwB1RegenerateTargetRow): the shield goes on the
// target as the ability resolves (CR 701.19a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6d474413-e72f-414e-872f-aa00d38b7da4",
		Name:         "Ragnar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{effects.LrwB1RegenerateTargetRow("{G}{W}{U}, {T}: Regenerate target creature.",
			effects.Plus(effects.ManaCost("{G}{W}{U}"), effects.TapCost()), effects.TargetCreature("target creature"))},
	})
}
