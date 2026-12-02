package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cabal Torturer — Creature — Human Minion {1}{B}{B}, 1/1 (Torment, S82 gap
// d001, #5612):
//
//	"{B}, {T}: Target creature gets -1/-1 until end of turn.
//	 Threshold — {3}{B}{B}, {T}: Target creature gets -2/-2 until end of turn.
//	 Activate only if there are seven or more cards in your graveyard."
//
// Korozda Gorgon's shrink, and Barbarian Ring's threshold activation condition.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fbd295ee-545a-4eab-b000-c0b228dd412d",
		Name:         "Cabal Torturer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{B}, {T}: Target creature gets -1/-1 until end of turn.",
				Purpose: effects.ForTargets(effects.HarmUntilEOT(0, -1, -1)),
				Cost:    effects.Plus(effects.ManaCost("{B}"), effects.TapCost()),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.BoostFirstTargetB830("Cabal Torturer", -1, -1),
			},
			{
				Label:     "Threshold — {3}{B}{B}, {T}: Target creature gets -2/-2 until end of turn. Activate only if there are seven or more cards in your graveyard.",
				Purpose:   effects.ForTargets(effects.HarmUntilEOT(0, -2, -2)),
				Cost:      effects.Plus(effects.ManaCost("{3}{B}{B}"), effects.TapCost()),
				Targets:   effects.TargetCreature("target creature"),
				Condition: effects.GraveyardAtLeast(7, nil),
				Effect:    effects.BoostFirstTargetB830("Cabal Torturer", -2, -2),
			},
		},
	})
}
