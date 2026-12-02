package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skirk Outrider — Creature — Goblin {3}{R}, 2/2 (Legions, S82 OLD gap batch
// d036, #5609):
//
//	"As long as you control a Beast, this creature gets +2/+2 and has trample."
//
// Two statics with one condition (Battle Brawler's shape): +2/+2 in layer 7c (CR
// 613.4c) and trample in layer 6 (CR 613.1f), both read live from the Beasts its
// controller controls through the layered view, so a changeling counts.
//
// No simplification.
func init() {
	beast := effects.SelfWhileYouControlA(effects.Subtype("Beast"))
	pump := game.StaticAbility{
		Label:     "As long as you control a Beast, this creature gets +2/+2.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: beast,
		Apply:     effects.PumpBy(2, 2),
	}
	trample := effects.KeywordGrant(beast, "trample")
	trample.Label = "As long as you control a Beast, this creature has trample."
	effects.Register(effects.Spec{
		OracleID:     "40e52554-74e9-4d15-9a38-fc945f7d7ab8",
		Name:         "Skirk Outrider",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{pump, trample},
	})
}
