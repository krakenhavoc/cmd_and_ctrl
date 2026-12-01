package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shapeshifter — Artifact Creature — Shapeshifter {6}, */7-* (Antiquities, S82 OLD b888, #5640):
//
//	"As this creature enters, choose a number between 0 and 7.
//	 At the beginning of your upkeep, you may choose a number between 0 and 7.
//	 Shapeshifter's power is equal to the last chosen number and its toughness is equal to 7 minus that
//	 number."
//
// The number is stored on the permanent as it enters (Card.ChosenNumber) and read by a layer 7a
// characteristic-defining ability, so it is gone with the permanent and a copy chooses anew. The upkeep prompt
// opens on the number already chosen: keeping it is the same as not choosing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82a6d89d-9215-4540-b7d5-26cdd6afb05b",
		Name:         "Shapeshifter",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.OldB888ShapeshifterAsEnters,
		Static:       []game.StaticAbility{effects.OldB888ShapeshifterPT()},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Shapeshifter — you may choose a number between 0 and 7", effects.OldB888ShapeshifterUpkeep),
		},
	})
}
