package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kami of Twisted Reflection — Creature — Spirit {1}{U}{U}, 2/2 (Champions of
// Kamigawa, #5603):
//
//	"Sacrifice this creature: Return target creature you control to its
//	 owner's hand."
//
// A sacrifice cost with a bounce on a creature of yours picked as the ability
// goes on the stack. The Kami itself is a legal target but is gone by
// resolution, so the ability does nothing for it (CR 608.2b); another creature
// is returned to its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f23bc7a3-325b-4b37-a4d8-19f3b260ca3d",
		Name:         "Kami of Twisted Reflection",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Return target creature you control to its owner's hand.",
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:  effects.BounceEachLegalTarget,
		}},
	})
}
