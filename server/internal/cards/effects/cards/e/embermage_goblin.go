package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Embermage Goblin — Creature — Goblin Wizard {3}{R}, 1/1 (Onslaught):
//
//	"When this creature enters, you may search your library for a card named
//	 Embermage Goblin, reveal it, put it into your hand, then shuffle.
//	 {T}: This creature deals 1 damage to any target."
//
// Wretched Throng's named search on an enters trigger, and a Prodigal
// Sorcerer ping.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f6e75db5-b119-4401-942c-bbaeeb694761",
		Name:         "Embermage Goblin",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Embermage Goblin — search your library for a card named Embermage Goblin",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return c.Name == "Embermage Goblin" },
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Optional:  true,
						Reason:    "Embermage Goblin — you may search for a card named Embermage Goblin",
					}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to any target.",
			Purpose: effects.ForTargets(effects.DamageToTarget(0, 1)),
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DamageToFirstTargetStep(1)(item, effects.NewContext(g, item))
			},
		}},
	})
}
