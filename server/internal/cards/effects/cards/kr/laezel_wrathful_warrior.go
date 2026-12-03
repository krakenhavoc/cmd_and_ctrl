package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lae'zel, Wrathful Warrior — Legendary Creature — Gith Warrior {3}{R}{W}, 3/6
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Lae'zel, Githyanki Warrior (S7-07):
//
//	"Double strike
//	 When this creature enters or specializes, create two 1/1 white Soldier
//	 creature tokens."
//
// One ability with two conditions: the creature entering, or the card
// specializing (EventSpecialize).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3f520cbb-4c02-468d-9861-be2cc6cbf6a9",
		Name:            "Lae'zel, Wrathful Warrior",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventETB, game.EventSpecialize}, effects.Self,
				"Lae'zel, Wrathful Warrior — create two 1/1 white Soldier creature tokens", effects.LaezelWrathfulSoldiers),
		},
	})
}
