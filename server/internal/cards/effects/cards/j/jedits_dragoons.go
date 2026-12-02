package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jedit's Dragoons — Creature — Cat Soldier {5}{W}, 2/5 (Time Spiral, #5596):
//
//	"Vigilance
//	 When this creature enters, you gain 4 life."
//
// Vigilance is printed; the enters trigger is Azorius Herald's lifegain.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3f6df152-a0b9-441a-a8aa-8bb77f70d491",
		Name:            "Jedit's Dragoons",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Jedit's Dragoons — you gain 4 life", effects.Do(effects.GainLife{Amount: 4})),
		},
	})
}
