package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Whipcorder — Creature — Human Soldier Rebel {W}{W}, 2/2 (Onslaught,
// #5610):
//
//	"{W}, {T}: Tap target creature.
//	 Morph {W} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// Akroan Mastiff's tapper with Boneknitter's morph: face down it is a 2/2
// with no ability (CR 708.2), so the tap ability waits until it is turned
// face up for {W} (CR 702.37).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "4a4c187e-e10b-4fd2-b70b-6401bb0595c5",
		Name:             "Whipcorder",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{W}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}: Tap target creature.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.Plus(effects.ManaCost("{W}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
