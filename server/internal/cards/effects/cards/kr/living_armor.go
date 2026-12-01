package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Living Armor — Artifact {4} (The Dark, S82 OLD b861, #5638):
//
//	"{T}, Sacrifice this artifact: Put X +0/+1 counters on target creature,
//	where X is that creature's mana value."
//
// Coral Reef's +0/+1 counter (a power/toughness counter, CR 122.1a) in the
// amount of the target's mana value, read as the ability resolves (CR 608.2).
// The sacrifice is a cost, so the artifact is gone before the ability
// resolves; a target that left in response gets nothing (CR 608.2b), and a
// creature of mana value 0 gets none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a32b0d1-d9dc-4d24-ae60-3f3a0e18ec03",
		Name:         "Living Armor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this artifact: Put X +0/+1 counters on target creature, where X is that creature's mana value.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				c, ok := g.LookupCardForEffect(id)
				if !ok {
					return nil
				}
				mv, ok := g.ManaValueForEffect(c)
				if !ok || mv <= 0 {
					return nil
				}
				return effects.AddCounter{Target: id, Kind: "+0/+1", N: mv}.Apply(ctx)
			},
		}},
	})
}
