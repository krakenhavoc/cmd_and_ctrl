package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dwarven Blastminer — Creature — Dwarf {1}{R}, 1/1 (Onslaught):
//
//	"{2}{R}, {T}: Destroy target nonbasic land.
//	 Morph {R}"
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "b373e978-c58b-465a-b68a-9d4acec9dce0",
		Name:             "Dwarven Blastminer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{R}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{R}, {T}: Destroy target nonbasic land.",
			Cost:    effects.Plus(effects.ManaCost("{2}{R}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target nonbasic land", effects.Land(), effects.B10NonbasicLand()),
			Effect:  effects.DestroyChosenPermanent,
		}},
	})
}
