package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Feeding Grounds — Plane — Muraganda (Planechase Anthology, S82 gap7, #6479):
//
//	"Red spells cost {1} less to cast.
//	 Green spells cost {1} less to cast.
//	 Whenever chaos ensues, put X +1/+1 counters on target creature, where X is
//	 that creature's mana value."
//
// A plane (ADR 0216 §6). The two statics are two separate reductions, as
// printed: a spell that is both red and green gets both (CR 601.2f), priced from
// the command zone while the plane is face up (CR 901.7). The chaos ability
// (CR 311.7) reads the target's mana value as it resolves; a creature that is no
// longer a legal target (CR 608.2b) gets nothing, and a token or a creature with
// no mana cost has mana value 0 (CR 202.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b1eff630-b56c-48a5-ac21-836a60157b35",
		Name:         "Feeding Grounds",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Red spells cost {1} less to cast.", effects.ColoredSpell("R")),
			effects.CostsLess(1, "Green spells cost {1} less to cast.", effects.ColoredSpell("G")),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Feeding Grounds — put X +1/+1 counters on target creature, X its mana value",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					c, ok := g.LookupCardForEffect(t)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: t, Kind: game.CounterPlusOne, N: c.ManaValue()}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}
