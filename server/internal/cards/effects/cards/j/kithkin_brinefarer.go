package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kithkin Brinefarer — Creature — Kithkin Warrior Bard {1}{G}{W}, 3/3
// (Alchemy: Lorwyn Eclipsed; S82 GAP7 batch f185, #6479):
//
//	"Whenever a Kithkin card is put into your hand from your library,
//	 conjure a duplicate of that card into your hand.
//	 Whenever you attack, Kithkin creature cards in your hand perpetually
//	 get +1/+1."
//
// "Put into your hand from your library" is any move of a card from your
// library to your hand: a draw (EventDrawCard) or any other move
// (EventZoneMove: a tutor, a seek, "put it into your hand"), each one card
// and one trigger. The card is a Kithkin as it is in your hand (a
// changeling is one). The duplicate (S7-13) is that card's printed card
// and perpetual changes; it is conjured, not put into your hand from your
// library, so it does not trigger the ability again.
//
// "Whenever you attack" is once per attack declaration (OncePerBatch,
// Bard, Heir of Girion's shape). The Kithkin creature cards are the ones
// in your hand as the ability resolves; each perpetually gets +1/+1
// (S7-04), which stays with it in every zone.
//
// No simplification.
func init() {
	const dupLabel = "Kithkin Brinefarer — conjure a duplicate of that card into your hand"
	dup := effects.OnAny([]game.EventKind{game.EventDrawCard, game.EventZoneMove}, kithkinBrinefarerFromLibrary, dupLabel,
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, item.Params.Object.ID)
			return err
		})
	dup.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, dupLabel)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	attack := effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return effects.AttackDeclaredByYou(ev, source.Controller)
	}, "Kithkin Brinefarer — Kithkin creature cards in your hand perpetually get +1/+1", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		p := g.PlayerByIDForEffect(ctx.Controller())
		if p == nil || p.Hand == nil {
			return nil
		}
		var ids []game.Card
		for _, c := range p.Hand.Cards {
			if c.IsCreature() && c.HasSubtypeWord("Kithkin") {
				ids = append(ids, c)
			}
		}
		for _, c := range ids {
			if err := effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.ModifyPTMod(1, 1)); err != nil {
				return err
			}
		}
		return nil
	}))
	effects.Register(effects.Spec{
		OracleID:     "17cec832-4c13-49e3-bf50-b2f83b93dcd5",
		Name:         "Kithkin Brinefarer",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{dup, attack},
	})
}

// kithkinBrinefarerFromLibrary is "a Kithkin card is put into your hand
// from your library": a card the source's controller owns moved from a
// library to a hand. A library and a hand hold only their owner's cards
// (CR 400.3), so that is your library and your hand, read off the event
// itself, wherever the card has gone since. It is a Kithkin card as the
// card is now (a changeling is one).
func kithkinBrinefarerFromLibrary(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.OldZone != game.ZoneLibrary || ev.NewZone != game.ZoneHand || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Owner == source.Controller && c.HasSubtypeWord("Kithkin")
}
