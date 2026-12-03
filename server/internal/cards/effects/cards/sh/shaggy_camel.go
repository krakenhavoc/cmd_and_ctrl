package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shaggy Camel — Host Creature — Camel {3}{W}, 3/3 (Unstable, #6479 f155):
//
//	"When this creature enters, creatures you control get +1/+1 until end of
//	 turn."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
// The creatures are those you control as it resolves, this one included
// (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e8492964-e4ff-480c-9350-656e8c71b816",
		Name:         "Shaggy Camel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.WhenThisEnters("Shaggy Camel — creatures you control get +1/+1 until end of turn",
				effects.Do(effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Power: 1, Toughness: 1,
					Label: "Shaggy Camel — creatures you control get +1/+1 until end of turn"}))),
		},
	})
}
