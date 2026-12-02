package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bant — Plane — Alara (Planechase Anthology, S82 gap7, #6479):
//
//	"All creatures have exalted. (Whenever a creature attacks alone, it gets
//	 +1/+1 until end of turn for each instance of exalted among permanents its
//	 controller controls.)
//	 Whenever chaos ensues, put a divinity counter on target green, white, or
//	 blue creature. That creature has indestructible for as long as it has a
//	 divinity counter on it."
//
// A plane (ADR 0216 §6). The static is a layer-6 keyword grant to every creature
// (CR 702.83); the engine derives each exalted trigger from the keyword, so every
// creature its controller has is an instance. The chaos ability (CR 311.7)
// puts the counter on a green, white or blue creature and gives that creature
// indestructible for as long as it has a divinity counter (CR 611.2b): the
// continuous effect belongs to the creature, not to the plane, so it outlives
// the plane and ends only when the last divinity counter is gone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82e67c57-6d7a-44cc-ba63-77ce887ab075",
		Name:         "Bant",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.KeywordGrant(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, game.KeywordExalted),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Bant — put a divinity counter on target green, white, or blue creature; it has indestructible while it has one",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.CounterThenWhileItHasIt(ctx, t, "divinity", "Bant — indestructible for as long as it has a divinity counter",
						game.AddKeywordsMod("indestructible"))
				}),
				effects.TargetCreature("target green, white, or blue creature", effects.Or(effects.OfColor("G"), effects.OfColor("W"), effects.OfColor("U")))),
		},
	})
}
