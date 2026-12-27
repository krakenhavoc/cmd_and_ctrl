package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skirk Commando — Creature — Goblin {1}{R}{R}, 2/1 (Archenemy, S82 OLD gap batch
// c020, #5580):
//
//	"Whenever this creature deals combat damage to a player, you may have it deal
//	 2 damage to target creature that player controls.
//	 Morph {2}{R} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// Mordant Dragon's damage trigger with a fixed 2: the target is a creature the
// damaged player controls (a clause that is a fact about what happened,
// TargetsFrom), the "may" is asked as it resolves (CR 603.5), and the damage is
// the Commando's own, dealt as it last existed if it has left (CR 608.2h).
// Morph is the keyword's face-down cast for {3} and the {2}{R} turn-up.
//
// No simplification.
func init() {
	const name = "Skirk Commando"
	effects.Register(effects.Spec{
		OracleID:         "c92f1d40-0441-4ede-9363-78821ff15f88",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(game.TriggeredAbility{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
				TargetsFrom: effects.S82OldB458TargetCreatureThatPlayerControls,
				Key:         name + " — have it deal 2 damage to target creature that player controls",
				Effect:      effects.B33DamageChosenTargetFromSource(2),
			}, name+" — have it deal 2 damage to target creature that player controls?"),
		},
	})
}
