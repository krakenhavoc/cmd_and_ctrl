package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grave Peril — Enchantment {1}{B} (Commander 2015, S82 gap batch c012, #5546):
//
//	"When a nonblack creature enters, sacrifice this enchantment. If you do,
//	 destroy that creature."
//
// Monkey Cage's trigger (any creature of any controller, the sacrifice, then a
// clause on what it did): the creature is named by the event and must still be
// that same object as the destroy happens (CR 400.7, the epoch rides the tail
// as its N). The destroy is "if you do", so it waits for the sacrifice (the
// keyed tail is told the Enchantment only when it really left) and does
// nothing if the Enchantment had already gone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f5a74cee-6b17-4ed4-bc05-94fac53f87d7",
		Name:         "Grave Peril",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.B33AnyCreatureEntered(ev, g) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && !c.HasColor(source.TextColor("B"))
			}, "Grave Peril — sacrifice it; if you do, destroy that creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if item.Trigger == nil || item.Trigger.Object == nil || !effects.OnBattlefield(g, ctx.Source()) {
						return nil
					}
					obj := item.Trigger.Object
					tail := ctx.Tail(gravePerilDestroy)
					tail.Carry = []uuid.UUID{obj.ID}
					tail.N = obj.Epoch
					return effects.SacrificePermanent{Target: ctx.Source(), ThenTail: tail}.Apply(ctx)
				}),
		},
	})
}

// gravePerilDestroy is "destroy that creature", once the sacrifice happened,
// if it is still the object that entered. An on-disk key: never renamed,
// never reused.
var gravePerilDestroy = effects.CardTail("s82-old-c012/grave-peril-destroy", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	id := o.Tail.Carry[0]
	if !effects.OnBattlefield(ctx.Game, id) || ctx.Game.ObjectEpochForEffect(id) != o.Tail.N {
		return nil
	}
	return effects.DestroyTarget{Target: id}.Apply(ctx)
})
