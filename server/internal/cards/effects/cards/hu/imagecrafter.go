package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Imagecrafter — Creature — Human Wizard {U}, 1/1 (Onslaught, S82 gap batch d045,
// #5610):
//
//	"{T}: Choose a creature type other than Wall. Target creature becomes that type
//	 until end of turn."
//
// Unnatural Selection's clause behind a {T} cost: the type is chosen as the
// ability resolves (CR 608.2d), Wall is not offered, and "becomes that type" sets
// the creature types (CR 205.1a, 613.1d) until end of turn (CR 611.2c).
//
// No simplification.
func init() {
	const name = "Imagecrafter"
	effects.Register(effects.Spec{
		OracleID:     "9a0c6b4d-b16a-4849-9106-047b009a99b3",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Choose a creature type other than Wall. Target creature becomes that type until end of turn.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.ChooseTypeOtherThanWallBecomes(name),
		}},
	})
}
