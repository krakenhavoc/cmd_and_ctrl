package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Polka Band — Creature — Goblin {R}{R}, 1/1 (Astral, S82 GAP10
// seam S10-09, #6479):
//
//	"{2}, {T}, Pay {R} for each target: Tap any number of random target
//	 creatures. Goblins tapped in this way do not untap during their
//	 controllers' next untap phases."
//
// The number of targets is announced with the activation as X and paid
// for as {X} in red mana only (SpendOnlyOnX), on top of {2}; the X targets
// are then drawn at random among the creatures, all different (CR 115.3),
// before anyone can respond (game/random_target_announce.go). More targets
// than there are creatures can't be announced. A Goblin this taps doesn't
// untap during its controller's next untap step; a target that was
// already tapped was not tapped this way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ca1bc31a-2cb1-4630-8513-a68816938c8a",
		Name:         "Goblin Polka Band",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Pay {R} for each target: Tap any number of random target creatures. Goblins tapped in this way do not untap during their controllers' next untap phases.",
			Cost:    effects.Plus(effects.ManaCost("{X}{2}"), effects.TapCost(), effects.SpendOnlyOnX("R")),
			Targets: effects.XRandomTargets(effects.TargetCreature("any number of random target creatures")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.TapTargetsFreezingSubtype(effects.NewContext(g, item), "Goblin", "Goblin Polka Band — doesn't untap during its controller's next untap step")
			},
		}},
	})
}
