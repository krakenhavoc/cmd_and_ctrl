package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inspiring Commander — Creature — Human Soldier {4}{W}{W}, 1/4 (Arena Beta,
// S82 gap7 f083, #6479):
//
//	"Whenever another creature you control with power 2 or less enters, you
//	 gain 1 life and draw a card."
//
// Mentor of the Meek's condition (AnotherCreatureWithPower2OrLessEnteredUnderYourControl):
// one trigger per small creature, its power read as it enters and not again as
// the ability resolves. The life and the card are one resolution.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b26b1d22-3882-4aa9-b86b-f3748a6c9a25",
		Name:         "Inspiring Commander",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.AnotherCreatureWithPower2OrLessEnteredUnderYourControl,
				"Inspiring Commander — you gain 1 life and draw a card",
				effects.Do(effects.GainLife{Amount: 1}, effects.DrawCards{N: 1})),
		},
	})
}
