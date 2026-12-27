package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kitsune Diviner — Creature — Fox Cleric {W}, 0/1 (Champions of Kamigawa,
// #5603):
//
//	"{T}: Tap target Spirit."
//
// A {T} ability (CR 302.6 summoning sickness applies) on a Spirit of any
// controller's, the Diviner's own Spirit side included. "Spirit" is a creature
// type (CR 205.3m), read through the layers and the card's text (CR 612.2); a
// target that is no longer a Spirit by resolution is skipped (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2281ab3f-fad7-4b42-9621-5c35fec4c0f6",
		Name:         "Kitsune Diviner",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Tap target Spirit.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target Spirit", effects.HasSubtype("Spirit")),
			Effect:  effects.TapTheFirstLegalTarget,
		}},
	})
}
