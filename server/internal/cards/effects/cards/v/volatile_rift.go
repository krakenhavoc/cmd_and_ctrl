package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volatile Rift — Enchantment {R/G}{R/G} (Alchemy: Lorwyn Eclipsed, S82 GAP7
// f122, #6479):
//
//	"Vivid — Whenever a creature card is put into your hand from your
//	 library, it perpetually gets +X/+0, where X is the number of colors
//	 among permanents you control."
//
// One trigger for each creature card that moves from your library to your
// hand (a draw or any other move: EventDrawCard and EventZoneMove). X is read
// as the ability resolves (the vivid count, CR 202.2: colors among permanents
// you control), and the card gets the change only while it is still the card
// in a hand (CR 400.7). Perpetual (S7-04), so it stays in every zone.
//
// No simplification.
func init() {
	const label = "Volatile Rift — that card perpetually gets +X/+0, where X is the number of colors among permanents you control"
	t := effects.OnAny([]game.EventKind{game.EventDrawCard, game.EventZoneMove}, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.OldZone != game.ZoneLibrary || ev.NewZone != game.ZoneHand || ev.CardID == uuid.Nil {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.Owner == source.Controller && c.IsCreature()
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		obj := item.Params.Object
		if g.ObjectEpochForEffect(obj.ID) != obj.Epoch {
			return nil
		}
		x := len(effects.ColorsAmongPermanentsYouControl(g, ctx.Controller()))
		if x == 0 {
			return nil
		}
		return effects.PerpetuallyModifyCard(ctx, obj.ID, game.ModifyPTMod(x, 0))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "e250906c-c8b7-4f31-8fc3-e98bf36a7f0a",
		Name:         "Volatile Rift",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
