package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snapping Thragg — Creature — Beast {4}{R}, 3/3 (Onslaught, S82, #5610):
//
//	"Whenever this creature deals combat damage to a player, you may have it
//	 deal 3 damage to target creature that player controls.
//	 Morph {4}{R}{R}"
//
// Blind Zealot's shape: the target is chosen among the damaged player's
// creatures as the trigger goes on the stack, and the "you may" is the
// trigger's own prompt. The 3 damage is the Thragg's (last-known information
// if it has left), dealt only if the target is still legal as it resolves
// (CR 608.2b). The face-down cast and the turn-up are the keyword's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "1a02cb6d-965a-4eeb-b126-8e153d4832a2",
		Name:             "Snapping Thragg",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{R}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WheneverThisDealsCombatDamageToAPlayer(
				"Snapping Thragg — you may have it deal 3 damage to target creature that player controls",
				effects.B33DamageChosenTargetFromSource(3)),
				effects.ControlledByThatPlayer(effects.TargetCreature("target creature that player controls"))),
				"Snapping Thragg — deal 3 damage to target creature that player controls?"),
		},
	})
}
