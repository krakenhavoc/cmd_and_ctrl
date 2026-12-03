package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Raven's Run — Plane — Shadowmoor (Planechase Anthology):
//
//	"All creatures have wither.
//	 Whenever chaos ensues, put a -1/-1 counter on target creature, two
//	 -1/-1 counters on another target creature, and three -1/-1 counters
//	 on a third target creature."
//
// The three targets are three clauses of one trigger, each a different
// creature from the earlier ones (CR 115.3 says one object can't fill
// two "another target" slots). A clause with no legal object puts its
// counters on nothing; the others still do (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b53e06af-be18-4f75-9dd0-7494ec867b13",
		Name:         "Raven's Run",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.KeywordGrant(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, "wither"), "All creatures have wither."),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Raven's Run — a -1/-1 counter on a creature, two on another, three on a third",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for slot, n := range []int{1, 2, 3} {
						t, ok := ctx.ClauseTarget(slot)
						if !ok || !ctx.IsTargetLegal(t) {
							continue
						}
						if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterMinusOne, N: n}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
				effects.Clauses(
					effects.TargetCreature("target creature"),
					effects.Distinct(effects.TargetCreature("another target creature")),
					effects.Distinct(effects.TargetCreature("a third target creature")),
				)),
		},
	})
}
