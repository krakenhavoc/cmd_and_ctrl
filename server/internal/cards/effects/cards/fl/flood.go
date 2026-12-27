package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flood — Enchantment {U} (The Dark, S82 OLD b858, #5638):
//
//	"{U}{U}: Tap target creature without flying."
//
// Cephalid Retainer's tap, on an enchantment: the target is checked for flying as it is announced
// and again as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e8eb2abb-daf9-43e0-b909-d96b679f71c2",
		Name:         "Flood",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}{U}: Tap target creature without flying.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.ManaCost("{U}{U}"),
			Targets: effects.TargetCreature("target creature without flying", effects.Not(effects.HasKeyword("flying"))),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
