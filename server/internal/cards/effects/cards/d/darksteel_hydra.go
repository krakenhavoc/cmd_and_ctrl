package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darksteel Hydra — Artifact Creature — Phyrexian Hydra {X}{W}{B}{G}, */*
// (Alchemy):
//
//	"Indestructible
//	 Darksteel Hydra enters with X oil counters on it.
//	 Darksteel Hydra's power and toughness are each equal to twice the number
//	 of oil counters on it.
//	 When Darksteel Hydra enters, conjure a card named Darksteel Ingot and a
//	 card named Darksteel Plate into your hand."
//
// X is the spell's X (CR 107.3); the power and toughness are a
// characteristic-defining ability (CR 604.3, layer 7a) read live from the
// oil counters. Both conjured cards are real (ADR 0099 amendment
// 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "9f46989f-e12e-4086-87f5-da650bc65322",
		Name:                       "Darksteel Hydra",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		PrintedKeywords:            []string{"indestructible"},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(effects.OilCounter)},
		Static: []game.StaticAbility{{
			Label:     "Darksteel Hydra's power and toughness are each equal to twice the number of oil counters on it.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				n := 2 * source.Counters[effects.OilCounter]
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Darksteel Hydra — conjure a card named Darksteel Ingot and a card named Darksteel Plate into your hand",
				effects.Do(effects.CheckConjure("Darksteel Hydra",
					effects.Conjure{Names: []string{"Darksteel Ingot", "Darksteel Plate"}, Zone: game.ZoneHand}))),
		},
	})
}
