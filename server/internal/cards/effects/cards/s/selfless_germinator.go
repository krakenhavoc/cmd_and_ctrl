package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Selfless Germinator — Creature — Treefolk Druid {G}, 2/1 (Alchemy):
//
//	"Exhaust — {1}: Conjure a card named Seed of Hope into your hand.
//	 (Activate each exhaust ability only once.)"
//
// Exhaust is CR 702.177a; the conjured Seed of Hope is a real card (ADR
// 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23bd515d-e03e-40c7-90fd-1d12ff412986",
		Name:         "Selfless Germinator",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Exhaust — {1}: Conjure a card named Seed of Hope into your hand.",
			Exhaust: true,
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{1}"),
			Effect: effects.Do(effects.CheckConjure("Selfless Germinator",
				effects.Conjure{Names: []string{"Seed of Hope"}, Zone: game.ZoneHand})),
		}},
	})
}
