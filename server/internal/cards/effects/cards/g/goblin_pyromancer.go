package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Pyromancer — Creature — Goblin Wizard {3}{R}, 2/2 (Onslaught):
//
//	"When this creature enters, Goblin creatures get +3/+0 until end of
//	 turn.
//	 At the beginning of the end step, destroy all Goblins."
//
// Two printed triggers. The boost is Extinction-style mass matching over
// the Goblins on the battlefield when it resolves (CR 611.2c), the
// Pyromancer included; the end-step trigger fires at every end step, on
// anyone's turn, and destroys every Goblin, anyone's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "696ee797-0c32-4bff-8c3d-02d05835b138",
		Name:         "Goblin Pyromancer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Goblin Pyromancer — Goblin creatures get +3/+0 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.BoostUntilEOT{Match: effects.OfCreatureType("Goblin"), Power: 3, Label: "Goblin Pyromancer — +3/+0"}.Apply(effects.NewContext(g, item))
				}),
			effects.TriggerWithPurpose(
				effects.On(game.EventBeginEndStep, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.B15EndStepBegan(ev)
				}, "Goblin Pyromancer — destroy all Goblins",
					func(g *game.Game, item *game.StackItem) error {
						return effects.DestroyAllMatching{Match: effects.And(effects.Creature(), effects.OfCreatureType("Goblin"))}.Apply(effects.NewContext(g, item))
					}),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}}),
		},
	})
}
