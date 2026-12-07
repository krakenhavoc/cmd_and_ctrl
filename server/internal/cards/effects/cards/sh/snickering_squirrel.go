package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Snickering Squirrel — {B} Creature — Squirrel Advisor 1/1 (Unsanctioned,
// S82 gap8 batch g013, seam S8-04):
//
//	"You may tap this creature to increase the result of a die any player
//	 rolled by 1."
//
// An increase in the dice roll's modify window (game/dice_modifiers.go, CR
// 706.2a, 706.2b), paid by tapping it: not the {T} symbol, so it may be used
// the turn it enters (CR 302.6). The planar die has no number (CR 706.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce20906f-a031-4d5f-972a-62f607570a43",
		Name:         "Snickering Squirrel",
		Completeness: effects.CompletenessFull,
		DiceModifiers: []game.DiceModifier{{
			Label: "Snickering Squirrel", Amount: 1, AnyPlayer: true, TapSelf: true,
		}},
	})
}
