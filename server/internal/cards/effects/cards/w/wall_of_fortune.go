package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wall of Fortune — {1}{U} Artifact Creature — Wall 0/4 (Unsanctioned, S82
// gap8 batch g013, seam S8-04):
//
//	"Defender
//	 You may tap an untapped Wall you control to have any player reroll a die
//	 that player rolled."
//
// A reroll in the dice roll's modify window (game/dice_modifiers.go, CR
// 706.2a, 706.2b), offered on any player's die and paid by tapping an
// untapped Wall its controller controls (this one or another; a changeling
// is a Wall). Not the {T} symbol, so summoning sickness does not matter (CR
// 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "00378902-90f3-465a-b917-23c0e81a7400",
		Name:            "Wall of Fortune",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		DiceModifiers: []game.DiceModifier{{
			Label: "Wall of Fortune", Reroll: true, AnyPlayer: true, TapSubtype: "Wall",
		}},
	})
}
