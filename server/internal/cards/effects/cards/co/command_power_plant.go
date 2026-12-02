package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Command Power Plant — Land (Unknown Event, S82 gap7 f054, #6479):
//
//	"{T}: Add one mana of any color in your commander's color identity. If
//	 you control a Command Tower and a Command Mine, add two mana of any
//	 color in your commander's color identity instead.
//	 Command Towers you control have "{T}: If you control a Command Mine and
//	 a Command Power Plant, add three mana of any color in your commander's
//	 color identity.""
//
// Command Mine's ability with the partners swapped, and a layer-6 grant of a
// mana ability to every Command Tower its controller controls (Command Tower
// keeps its own ability too). The granted ability adds nothing unless its
// controller controls a Command Mine and a Command Power Plant when it is
// activated.
//
// No simplification.
func init() {
	const towerGrant = "command-power-plant/tower-three-mana"
	effects.Register(effects.Spec{
		OracleID:     "d01f1b05-33c2-4143-9b02-c13ea931ab01",
		Name:         "Command Power Plant",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:                      effects.ManaAbilityCost{Tap: true},
			ProducedFunc:              effects.CommandPowerPlantProduced,
			Label:                     "Add one mana of any color in your commander's color identity. If you control a Command Tower and a Command Mine, add two instead",
			NarrowToCommanderIdentity: true,
		}},
		Grants: []effects.AbilityGrant{{
			Key: towerGrant,
			Mana: []effects.ManaAbility{{
				Cost:                      effects.ManaAbilityCost{Tap: true},
				ProducedFunc:              effects.CommandTowerGrantedProduced,
				Label:                     "If you control a Command Mine and a Command Power Plant, add three mana of any color in your commander's color identity",
				NarrowToCommanderIdentity: true,
			}},
			Text: "{T}: If you control a Command Mine and a Command Power Plant, add three mana of any color in your commander's color identity.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilities(effects.CommandTowersYouControl, towerGrant),
				"Command Towers you control have \"{T}: If you control a Command Mine and a Command Power Plant, add three mana of any color in your commander's color identity.\""),
		},
	})
}
