package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Saga — Enchantment Land — Saga (Alchemy: Reality Fracture, yfra;
// S82 GAP7 batch f193, #6479):
//
//	"I — This Saga gains "{T}: Add {U}."
//	 II — This Saga gains "{U}, {T}: Conjure a card named Jace's Sentinel
//	      onto the battlefield."
//	 III — Empower Jace 3."
//
// Urza's Saga's shape: chapters I and II give the Saga its own abilities for
// the rest of the game, pinned to this object (SagaGainsItself, CR 611.2a,
// CR 400.7), and chapter III is CR 701.71a's EmpowerJace. Jace's Sentinel is
// a conjurable record and a catalog card. The Saga is sacrificed after III
// like any Saga (CR 714.4).
//
// No simplification.
const (
	jacesSagaBlue     = "jaces-saga/blue"
	jacesSagaSentinel = "jaces-saga/sentinel"
)

func init() {
	sentinel := effects.CheckConjure("Jace's Saga", effects.Conjure{Names: []string{"Jace's Sentinel"}, Zone: game.ZoneBattlefield})
	effects.Register(effects.Spec{
		OracleID:     "7b313878-37fc-4bd1-9614-83e27e982e0f",
		Name:         "Jace's Saga",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			effects.TapForManaGrant(jacesSagaBlue, "{U}", "Add {U}", "{T}: Add {U}."),
			{
				Key: jacesSagaSentinel,
				Activated: []effects.ActivatedAbility{{
					Label:   "{U}, {T}: Conjure a card named Jace's Sentinel onto the battlefield",
					Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
					Cost:    effects.Plus(effects.ManaCost("{U}"), effects.TapCost()),
					Effect:  effects.Do(sentinel),
				}},
				Text: "{U}, {T}: Conjure a card named Jace's Sentinel onto the battlefield.",
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, "Jace's Saga — this Saga gains \"{T}: Add {U}.\"",
				effects.SagaGainsItself(jacesSagaBlue, "Jace's Saga — gains \"{T}: Add {U}.\"")),
			effects.ChapterTrigger(2, "Jace's Saga — this Saga gains the Jace's Sentinel ability",
				effects.SagaGainsItself(jacesSagaSentinel, "Jace's Saga — gains \"{U}, {T}: Conjure a card named Jace's Sentinel onto the battlefield.\"")),
			effects.ChapterTrigger(3, "Jace's Saga — empower Jace 3", effects.Do(effects.EmpowerJace{N: 3})),
		},
	})
}
