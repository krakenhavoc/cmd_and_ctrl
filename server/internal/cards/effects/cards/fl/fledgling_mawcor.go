package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fledgling Mawcor — Creature — Beast {3}{U}, 2/2 (Time Spiral, S82 OLD gap
// batch d095, #5596):
//
//	"Flying
//	 {T}: This creature deals 1 damage to any target.
//	 Morph {U}{U}"
//
// Mawcor's flying and ping with the shared morph alternative cost (face down
// for {3}, turned up for {U}{U}). Face down it is a 2/2 with no text, so the
// ping is not there until it is turned up (CR 708.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "195f4bda-a5b9-4ac7-aa32-9ae5e5b0d374",
		Name:             "Fledgling Mawcor",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to any target.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Effect:  effects.SourceDealsDamageToEachLegalTarget(1),
		}},
	})
}
