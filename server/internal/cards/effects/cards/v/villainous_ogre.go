package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const villainousOgreGrant = "villainous-ogre/regenerate"

// Villainous Ogre — Creature — Ogre Warrior {2}{B}, 3/2 (Champions of Kamigawa,
// #5603):
//
//	"This creature can't block.
//	 As long as you control a Demon, this creature has "{B}: Regenerate this
//	 creature.""
//
// A can't-block static (Risen Executioner's) and a layer-6 grant of the
// regeneration row to this creature itself, switched on and off with the board
// as the layer pass runs. "Demon" reads through a text change (CR 612.2).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "30b54308-73c7-4352-a62c-10f69ab6ff22",
		Name:         "Villainous Ogre",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       villainousOgreGrant,
			Activated: []effects.ActivatedAbility{effects.RegenerateThisRow("{B}")},
			Text:      "{B}: Regenerate this creature.",
		}},
		Static: []game.StaticAbility{
			effects.RestrictSelf(game.CantBlock),
			effects.GrantAbilities(effects.SelfWhileYouControlA(effects.Subtype("Demon")), villainousOgreGrant),
		},
	})
}
