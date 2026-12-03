package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mythweaver Poq — Legendary Creature — Cat Shaman {3}{G}, */* (Alchemy:
// The Lost Caverns of Ixalan; S82 GAP7 batch f185, #6479):
//
//	"Mythweaver Poq's power and toughness are each equal to the number of
//	 lands you control.
//	 Whenever one or more nontoken lands enter under your control, for
//	 each of them, conjure a duplicate of it onto the battlefield. This
//	 ability triggers only once each turn."
//
// The P/T is the lands-you-control characteristic-defining ability (CR
// 604.3, layer 7a). The trigger waits for its entry batch to settle
// (ThatManyEvents, CR 603.2c: one trigger for lands entering together)
// and notes every nontoken land of the batch that entered under your
// control as it triggers, so "each of them" is the whole batch whatever
// happens to them before it resolves. Each duplicate (S7-13) is the
// land's printed card and perpetual changes, entering under your
// control through the ordinary entry. "Only once each turn" is
// TriggersOnlyOnceEachTurn, which also keeps the duplicates' own entry
// (nontoken lands entering under your control) from triggering it again.
//
// No simplification.
func init() {
	const label = "Mythweaver Poq — for each of them, conjure a duplicate of it onto the battlefield"
	t := effects.WithAtBatchEnd(effects.On(game.EventETB, mythweaverPoqLandEntered, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, obj := range item.Params.Objects {
			if _, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneBattlefield, game.KeyedTail{}, obj.ID); err != nil {
				return err
			}
		}
		return nil
	}), effects.ThatManyEvents())
	t = effects.TriggersOnlyOnceEachTurn(t)
	t.Build = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		for i := len(g.Events) - 1; i >= 0; i-- {
			e := g.Events[i]
			if e.Batch < ev.Batch {
				break
			}
			if e.Batch != ev.Batch || !mythweaverPoqLandEntered(e, source, lki, g) {
				continue
			}
			item.Params.Objects = append([]game.ObjectRef{{ID: e.CardID, Epoch: g.ObjectEpochForEffect(e.CardID)}}, item.Params.Objects...)
		}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "cfa28073-b7c7-46b8-84c3-0a9ec961dbb2",
		Name:         "Mythweaver Poq",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.LandsYouControlPT("Mythweaver Poq's power and toughness are each equal to the number of lands you control.")},
		Triggered:    []game.TriggeredAbility{t},
	})
}

// mythweaverPoqLandEntered is "a nontoken land enters under your control".
func mythweaverPoqLandEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
	return ok && c.IsLand() && !c.IsToken()
}
