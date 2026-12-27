package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Deathgrip — Enchantment {B}{B} (Limited Edition Alpha, S82 OLD batch 906, #5642):
//
//	"{B}{B}: Counter target green spell."
//
// Lifeforce's mirror: a counter for a green spell, judged at activation and
// again as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "20ae75a7-14ca-4366-af0a-3f3f02159f3f",
		Name:         "Deathgrip",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}{B}: Counter target green spell.",
			Purpose: effects.ForTargets(effects.CountersTarget(0)),
			Cost:    effects.ManaCost("{B}{B}"),
			Targets: effects.TargetSpell("target green spell", effects.OfColor("G")),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
