package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scion of Shiv — Creature — Dragon {2}{R}{R}, 3/3 (Alchemy: Jumpstart 2021,
// S82 GAP7 f116, #6479):
//
//	"Flying
//	 {2}{R}: Scion of Shiv perpetually gets +1/+0."
//
// Each activation adds one more perpetual +1/+0 to the card (S7-04), kept in
// every zone; an activation does nothing to a Scion that has left the
// battlefield and come back as a new object (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a689fabe-24b6-4cc5-bab5-931edde6f451",
		Name:            "Scion of Shiv",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{R}: Scion of Shiv perpetually gets +1/+0.",
			Cost:    effects.ManaCost("{2}{R}"),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(1, 0)}}),
		}},
	})
}
