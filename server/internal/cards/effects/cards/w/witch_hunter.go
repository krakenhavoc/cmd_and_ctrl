package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Witch Hunter — Creature — Human Cleric {2}{W}{W}, 1/1 (The Dark, S82 OLD b857, #5638):
//
//	"{T}: This creature deals 1 damage to target player or planeswalker.
//	 {1}{W}{W}, {T}: Return target creature an opponent controls to its owner's hand."
//
// Both rows tap, so summoning sickness applies (CR 302.6). The first aims at a player or a
// planeswalker only, never a creature; the second at a creature an opponent controls.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5fc1f04a-2c39-4b3a-b62e-6e30c3d8a583",
		Name:         "Witch Hunter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to target player or planeswalker.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetPlayerOrPlaneswalker(),
			Effect:  effects.DealDamageToTheTarget(1),
		}, {
			Label:   "{1}{W}{W}, {T}: Return target creature an opponent controls to its owner's hand.",
			Purpose: game.Purpose{RemovesByBounce: true},
			Cost:    effects.Plus(effects.ManaCost("{1}{W}{W}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
			Effect:  effects.BounceTheTargetToHand,
		}},
	})
}
