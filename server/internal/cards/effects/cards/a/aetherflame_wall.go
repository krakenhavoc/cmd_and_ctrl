package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aetherflame Wall — Creature — Wall {1}{R}, 0/4 (Time Spiral, S82 OLD gap
// batch d093, #5596):
//
//	"Defender
//	 This creature can block creatures with shadow as though it had shadow.
//	 {R}: This creature gets +1/+0 until end of turn."
//
// Wall of Diffusion's shadow waiver and Arcbound Whelp's firebreathing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6bb24767-687e-4ff6-b7ac-3bf969f4dfeb",
		Name:            "Aetherflame Wall",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		BlockRules:      []game.BlockRule{effects.CanBlockShadowAsThoughItHadShadow()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gets +1/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
			Cost:    effects.ManaCost("{R}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Aetherflame Wall — +1/+0 until end of turn"),
		}},
	})
}
