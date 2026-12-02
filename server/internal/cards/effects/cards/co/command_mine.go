package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Command Mine — Land (Unknown Event, S82 gap7 f054, #6479):
//
//	"{T}: Add one mana of any color in your commander's color identity. If
//	 you control a Command Tower and a Command Power Plant, add two mana of
//	 any color in your commander's color identity instead."
//
// Command Tower's ability with a derived output (CommandMineProduced): one
// pick, or two independent picks while the board has both partners. With no
// commander, or a colorless identity, the land adds no mana at all (CR
// 903.4f), which the engine handles for every such ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0765d1f4-b7a2-4215-842a-6eeeefab2da0",
		Name:         "Command Mine",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:                      effects.ManaAbilityCost{Tap: true},
			ProducedFunc:              effects.CommandMineProduced,
			Label:                     "Add one mana of any color in your commander's color identity. If you control a Command Tower and a Command Power Plant, add two instead",
			NarrowToCommanderIdentity: true,
		}},
	})
}
