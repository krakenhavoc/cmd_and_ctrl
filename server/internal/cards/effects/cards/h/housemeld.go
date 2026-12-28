package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Housemeld — Sorcery {2}{U}{U} (Alchemy: Duskmourn, S82 GAP7 f120, #6479):
//
//	"Exile target creature. The exiled card perpetually becomes an
//	 enchantment. At the beginning of your next end step, put it onto the
//	 battlefield under your control. (It loses all other card types.)"
//
// The card, once it is in exile, becomes only an enchantment for good (S7-04);
// a delayed trigger of yours (CR 603.7) puts that card onto the battlefield at
// your next end step, only if it is still in exile (CR 400.7). It enters as an
// enchantment with no creature type to matter and its printed abilities.
//
// No simplification.
var housemeldExiled = effects.CardTail("tail/gap7-f120-housemeld-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.Gap7PerpetuallyBecomesOnly(ctx, id, "Enchantment"); err != nil {
			return err
		}
		if err := (effects.ScheduleDelayedTrigger{
			Label:              "Housemeld — put the exiled card onto the battlefield under your control",
			ControllerTurnOnly: true,
			Cards:              []uuid.UUID{id},
			Body:               housemeldBody,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

var housemeldBody = game.SimpleDelayedBody("delayed/gap7-f120-housemeld-return", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range item.Targets {
		id := t.ID
		if t.Kind != game.TargetCard || id == uuid.Nil {
			continue
		}
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
			continue
		}
		if err := (effects.ReturnFromExile{Target: id, Controller: item.Controller}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}).PinsCards(game.ZoneExile)

func init() {
	effects.Register(effects.Spec{
		OracleID:     "903dbd51-674d-476e-b074-2954f74f435c",
		Name:         "Housemeld",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return effects.ExileTarget{Target: t.ID, ThenTail: ctx.Tail(housemeldExiled)}.Apply(ctx)
		},
	})
}
