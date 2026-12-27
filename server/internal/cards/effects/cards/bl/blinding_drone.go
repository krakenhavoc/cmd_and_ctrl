package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blinding Drone — Creature — Eldrazi Drone {1}{U}, 1/3 (Oath of the Gatewatch, #5545):
//
//	"Devoid (This card has no color.)
//	 {C}, {T}: Tap target creature. ({C} represents colorless mana.)"
//
// Devoid makes it colourless (CR 702.114a). The tap is Arashin
// Sunshield's row. {C} is colorless mana only, never generic (CR
// 107.4c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c924e240-02a0-46b5-b004-d5c42db277ec",
		Name:            "Blinding Drone",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDevoid},
		Activated: []effects.ActivatedAbility{{
			Label:   "{C}, {T}: Tap target creature.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.Plus(effects.ManaCost("{C}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
