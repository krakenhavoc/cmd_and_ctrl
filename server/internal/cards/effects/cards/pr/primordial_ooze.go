package cardspr

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Primordial Ooze — Creature — Ooze {R}, 1/1 (Legends, S82 OLD batch 873, #5639):
//
//	"This creature attacks each combat if able.
//	 At the beginning of your upkeep, put a +1/+1 counter on this creature.
//	 Then you may pay {X}, where X is the number of +1/+1 counters on it. If
//	 you don't, tap this creature and it deals X damage to you."
//
// The counter goes on first and X is read after it, at the moment the offer is
// made. Declining (or being unable to pay) taps the Ooze and has it deal X
// damage to its controller, X read again as the branch runs, from the Ooze as
// it last existed if it has left (CR 608.2h).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "133109c3-a2ca-4231-b3b1-baa700800b07",
		Name:         "Primordial Ooze",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AttacksEachCombat()},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Primordial Ooze — put a +1/+1 counter on it, then you may pay {X}; if you don't, tap it and it deals X damage to you",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					if err := (effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
						return err
					}
					x := oldB873OozeX(g, item.SourceCardID)
					return effects.MayPay{
						Chooser:  ctx.Controller(),
						Cost:     fmt.Sprintf("{%d}", x),
						Question: fmt.Sprintf("Primordial Ooze — pay {%d}? (If you don't, tap it and it deals %d damage to you.)", x, x),
						Then:     oldB873OozeBranches,
					}.Apply(ctx)
				}),
		},
	})
}

// oldB873OozeX is the number of +1/+1 counters on the Ooze now, or as it last
// existed once it has left the battlefield (CR 608.2h).
func oldB873OozeX(g *game.Game, id uuid.UUID) int {
	if c, ok := g.LookupCardForEffect(id); ok {
		return c.Counters[game.CounterPlusOne]
	}
	return 0
}

// oldB873OozeBranches is the offer's one registered key, an on-disk identity:
// never renamed, never reused. Paying does nothing more; declining taps the
// Ooze (while it is still the permanent that triggered) and has it deal X
// damage to its controller.
var oldB873OozeBranches = effects.PayUnlessBranches("pay-unless/s82-old-b873-primordial-ooze", nil,
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		x := oldB873OozeX(ctx.Game, ctx.Item.SourceCardID)
		if effects.SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			if err := (effects.TapTarget{Target: ctx.Item.SourceCardID}).Apply(ctx); err != nil {
				return err
			}
		}
		if x <= 0 {
			return nil
		}
		return effects.DamageController{N: x}.Apply(ctx)
	})
