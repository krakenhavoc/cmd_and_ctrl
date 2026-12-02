package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mistform Mutant — Creature — Illusion Mutant {4}{U}{U}, 3/4 (Onslaught, S82 gap
// batch d047, #5610):
//
//	"{1}{U}: Choose a creature type other than Wall. Target creature becomes that type
//	 until end of turn."
//
// Unnatural Selection's clause behind {1}{U}: the type is chosen as the ability
// resolves (CR 608.2d), Wall is not offered, and "becomes that type" sets the
// creature types (CR 205.1a, 613.1d) until end of turn (CR 611.2c).
//
// No simplification.
func init() {
	const name = "Mistform Mutant"
	effects.Register(effects.Spec{
		OracleID:     "0f4350e2-48c7-4d2b-9384-4864232756ad",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}: Choose a creature type other than Wall. Target creature becomes that type until end of turn.",
			Cost:    effects.ManaCost("{1}{U}"),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.OtherThanWallBecomes(name),
		}},
	})
}
