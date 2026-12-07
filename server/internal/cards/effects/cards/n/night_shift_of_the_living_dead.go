package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Night Shift of the Living Dead — {3}{B} Enchantment (Unfinity, S82 gap8
// batch g014, seam S8-04):
//
//	"After you roll a die, you may pay 1 life. If you do, increase or
//	 decrease the result by 1. Do this only once each turn.
//	 Whenever you roll a 6, create a 2/2 black Zombie Employee creature
//	 token."
//
// The first is an increase or decrease in the dice roll's modify window
// (game/dice_modifiers.go, CR 706.2a, 706.2b), once each turn, paid with 1
// life (CR 119.4). The second reads each die's final result, so a 5 made a 6
// makes a Zombie Employee and a 6 made a 5 does not. The planar die has no
// number (CR 706.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d758fd82-7ccb-441d-a948-0abaf0311892",
		Name:         "Night Shift of the Living Dead",
		Completeness: effects.CompletenessFull,
		DiceModifiers: []game.DiceModifier{{
			Label: "Night Shift of the Living Dead", Amount: 1, OrDecrease: true, Life: 1, OncePerTurn: true,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouRollAResultOf(6, "Night Shift of the Living Dead — create a 2/2 black Zombie Employee creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 black Zombie Employee"), N: 1})),
		},
	})
}
