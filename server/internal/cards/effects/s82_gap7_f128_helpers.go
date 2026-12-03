package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f128_helpers.go — S82 GAP7 batch f128 (#6479): perpetual changes
// (seam S7-04) of the Alchemy: Phyrexia and Alchemy: Tarkir/Outlaws cards.

// Gap7F128YouSacrificedAToken is "whenever you sacrifice a token": the
// sacrifice event fires before the zone move, so the token is still where it
// can be read.
func Gap7F128YouSacrificedAToken(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventSacrifice || ev.Actor != source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsToken()
}

// Gap7F128YourCardsInZones lists the ids of the cards in the given zones of
// `player` that match: "Insect cards in your graveyard, hand, and library".
func Gap7F128YourCardsInZones(g *game.Game, player uuid.UUID, match func(c game.Card) bool, hand, library, graveyard bool) []uuid.UUID {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	var ids []uuid.UUID
	add := func(z *game.Zone) {
		if z == nil {
			return
		}
		for _, c := range z.Cards {
			if match(c) {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	if graveyard {
		add(p.Graveyard)
	}
	if hand {
		add(p.Hand)
	}
	if library {
		add(p.Library)
	}
	return ids
}

// Gap7F128YourCreatures lists the creatures the effect's controller controls.
func Gap7F128YourCreatures(ctx *Context) []uuid.UUID {
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, And(Creature(), YouControl())) {
		ids = append(ids, c.InstanceID)
	}
	return ids
}

// Gap7F128PerpetuallyEach changes every card in ids the same way.
func Gap7F128PerpetuallyEach(ctx *Context, ids []uuid.UUID, mods ...game.Mod) error {
	for _, id := range ids {
		if err := PerpetuallyModifyCard(ctx, id, mods...); err != nil {
			return err
		}
	}
	return nil
}

// Gap7F128SpellOfBoon is the boon of Rothga, Bonded Engulfer: "When you cast a
// creature spell, it perpetually gets +X/+X, where X is its power." X is the
// spell card's power as the trigger resolves (it is the card's own, with its
// perpetual changes), and the change goes on only while it is still that
// spell (CR 400.7).
func Gap7F128RothgaBoon(label string) game.TriggeredAbility {
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		c, ok := g.LookupCardForEffect(obj.ID)
		if !ok || c.ObjectEpoch != obj.Epoch {
			return nil
		}
		x := c.Effective().Power
		if x == 0 {
			return nil
		}
		return PerpetuallyModifyCard(NewContext(g, item), obj.ID, game.ModifyPTMod(x, x))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}

// Gap7F128AlbiorixGrows is "Albiorix perpetually gets +1/+1" for a trigger
// that also works from exile: the change is the card's own wherever it sits,
// but only while it is still the object that triggered (CR 400.7), so a card
// that left and came back in response grows by nothing.
func Gap7F128AlbiorixGrows(g *game.Game, item *game.StackItem) error {
	id := item.SourceCardID
	if id == uuid.Nil {
		return nil
	}
	if ref := item.SourceObject; ref.ID == id && g.ObjectEpochForEffect(id) != ref.Epoch {
		return nil
	}
	return PerpetuallyModifyCard(NewContext(g, item), id, game.ModifyPTMod(1, 1))
}
