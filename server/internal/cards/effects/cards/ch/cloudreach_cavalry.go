package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cloudreach Cavalry — Creature — Human Soldier {1}{W}, 1/1 (Legions, S82 gap
// batch d031, #5609):
//
//	"As long as you control a Bird, this creature gets +2/+2 and has flying."
//
// Two statics under one condition, read live: the +2/+2 in layer 7c and the
// flying in layer 6 (CR 613.1f, 613.4c), each on this creature alone while its
// controller controls a Bird (the Cavalry itself is a Human Soldier, not a Bird).
//
// No simplification.
func init() {
	pump := game.StaticAbility{
		Label:     "As long as you control a Bird, this creature gets +2/+2.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: effects.SelfWhileYouControlA(effects.HasSubtype("Bird")),
		Apply:     effects.PumpBy(2, 2),
	}
	flying := effects.KeywordGrant(effects.SelfWhileYouControlA(effects.HasSubtype("Bird")), "flying")
	flying.Label = "As long as you control a Bird, this creature has flying."
	effects.Register(effects.Spec{
		OracleID:     "fe4af83a-3554-44cd-94ed-18b773cf6d60",
		Name:         "Cloudreach Cavalry",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{pump, flying},
	})
}
