package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lukamina, Crocodile Form — Legendary Creature — Crocodile Druid {2}{G}{U}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Lukamina, Moon Druid (S7-07):
//
//	"When this creature specializes, tap target nonland permanent an opponent
//	 controls. That permanent doesn't untap during its controller's untap step
//	 for as long as you control Lukamina, Crocodile Form.
//	 When Lukamina, Crocodile Form dies, it unspecializes. If it unspecializes
//	 this way, return it to the battlefield tapped."
//
// The hold is Icefall Regent's: recorded only while Lukamina is on the
// battlefield under your control (CR 611.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56cb1a5d-4256-467c-a185-8f3d31030158",
		Name:         "Lukamina, Crocodile Form",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisSpecializes("Lukamina, Crocodile Form — tap target nonland permanent an opponent controls; it doesn't untap while you control Lukamina", effects.LukaminaCrocodileHold),
				effects.TargetPermanent("target nonland permanent an opponent controls", effects.And(effects.Nonland(), effects.OpponentControls()))),
			effects.LukaminaDies("Lukamina, Crocodile Form"),
		},
	})
}
