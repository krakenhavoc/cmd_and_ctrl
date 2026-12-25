package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Arena — Enchantment for {1}{B}{B}:
//
//	"At the beginning of your upkeep, you draw a card and lose 1
//	 life."
//
// S19 sub-PR 5: the first "your upkeep" trigger on the auto-fire
// pipeline. EventBeginUpkeep carries the active player in Actor;
// AppliesTo gates on Actor == Controller so the Arena only fires on
// its own controller's upkeep (not every player's). Mandatory: the
// trigger goes on the stack at upkeep and the life loss + draw
// happen when it resolves, in the printed order: the card is drawn
// first, then the life is lost (a draw trigger sees the pre-loss
// life total, and a controller at 1 life still draws before the
// state-based action ends them). The body is a Do of the two steps,
// so the row declares a footprint (a draw, then the controller's loss
// of 1, #7779) and beside Bitterblossom or another independent upkeep
// trigger the batch goes on with no order prompt.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee579a32-a048-4335-b966-231ba731cdea",
		Name:         "Phyrexian Arena",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8169: the row declares its card and its life, so the bot
			// prices the cast as the engine it is (Fires your_upkeep, one
			// draw, 1 life a firing) instead of a bare enchantment.
			effects.TriggerWithPurpose(effects.AtYourUpkeep("Phyrexian Arena — draw a card, lose 1 life", effects.Do(
				effects.DrawCards{N: 1},
				effects.GainLife{Amount: -1},
			)), game.Purpose{Fires: game.FiresYourUpkeep, Draws: 1, ControllerLosesLife: 1}),
		},
	})
}
