package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saltskitter — Creature — Wurm {3}{W}, 3/4 (Future Sight, #5594):
//
//	"Whenever another creature enters, exile this creature. Return this
//	 creature to the battlefield under its owner's control at the beginning of
//	 the next end step."
//
// A trigger on any other creature entering, whoever controls it. It exiles the
// Saltskitter and schedules its return (Mistmeadow Witch's exile-and-return):
// the delayed trigger returns it under its owner's control at the beginning of
// the next end step, which is this turn's if it is not yet over. A Saltskitter
// that has already left the battlefield by resolution is not exiled again
// (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "831e9f71-9664-4dbb-94f5-935d7cf95d77",
		Name:         "Saltskitter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.CardID == source.InstanceID {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && effects.OnBattlefield(g, ev.CardID)
			}, "Saltskitter — exile this creature; return it at the beginning of the next end step",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.ExileCardsThenScheduleReturn(ctx, []uuid.UUID{item.SourceCardID}, "Saltskitter — return it to the battlefield")
				}),
		},
	})
}
