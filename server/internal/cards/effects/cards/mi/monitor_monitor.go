package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Monitor Monitor — {2}{U}{U} Creature — Human Employee 2/5 (Unfinity, S82
// gap8 batch g014, seam S8-04):
//
//	"When this creature enters, open an Attraction. (Put the top card of
//	 your Attraction deck onto the battlefield.)
//	 Once each turn, you may pay {1} to reroll one or more dice you rolled."
//
// The reroll is in the dice roll's modify window (game/dice_modifiers.go, CR
// 706.2a, 706.2b): one {1} rerolls every die of the roll its controller
// chooses, together, once each turn. The mana is paid from the pool, then by
// the auto-tapper (CR 706.2a: the chance to activate mana abilities).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f59fe075-f507-4a2c-a65c-725ff3084bd0",
		Name:         "Monitor Monitor",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.WhenThisEntersOpenAnAttraction("Monitor Monitor")},
		DiceModifiers: []game.DiceModifier{{
			Label: "Monitor Monitor", Reroll: true, Several: true, OncePerTurn: true, Mana: "{1}",
		}},
	})
}
