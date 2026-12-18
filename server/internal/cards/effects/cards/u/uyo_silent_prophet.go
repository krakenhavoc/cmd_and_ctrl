package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Uyo, Silent Prophet — Legendary Creature — Moonfolk Wizard {4}{U}{U}, 4/4
// (Commander 2013, S82 gap batch c016, #5560):
//
//	"Flying
//	 {2}, Return two lands you control to their owner's hand: Copy target
//	 instant or sorcery spell. You may choose new targets for the copy."
//
// Flying rides PrintedKeywords. The two lands are a cost, named as the ability
// is activated and returned before it goes on the stack (CR 601.2h; Flooded
// Shoreline's shape); a board with fewer than two cannot activate it (CR 118.3).
// The target is any instant or sorcery spell, whoever controls it; the copy is
// Rootha's, controlled by Uyo's controller, who may choose new targets.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "93da1e63-54d6-4b05-af91-f13e7e111176",
		Name:            "Uyo, Silent Prophet",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Return two lands you control to their owner's hand: Copy target instant or sorcery spell. You may choose new targets for the copy.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.ReturnNToHand(2, "two lands you control", effects.Land())),
			Targets: effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
			Purpose: effects.ForTargets(effects.CopiesTarget(0)), // #6758
			Effect:  effects.CopyTargetedSpell,
		}},
	})
}
