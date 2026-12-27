package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spark Mage — Creature — Dwarf Wizard {R}, 1/1 (Odyssey, #5613):
//
//	"Whenever this creature deals combat damage to a player, you may have this
//	 creature deal 1 damage to target creature that player controls."
//
// Skirk Commando's damage trigger with a fixed 1: the target is a creature the
// damaged player controls, the "may" is asked as it resolves (CR 603.5), and the
// damage is the Mage's own.
//
// No simplification.
func init() {
	const name = "Spark Mage"
	effects.Register(effects.Spec{
		OracleID:     "f427a1ed-d7ca-40e5-a759-a1096bad166d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(game.TriggeredAbility{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
				TargetsFrom: effects.S82OldB458TargetCreatureThatPlayerControls,
				Key:         name + " — have it deal 1 damage to target creature that player controls",
				Effect:      effects.B33DamageChosenTargetFromSource(1),
			}, name+" — have it deal 1 damage to target creature that player controls?"),
		},
	})
}
