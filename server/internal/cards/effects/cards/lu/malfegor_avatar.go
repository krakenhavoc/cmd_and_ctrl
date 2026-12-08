package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Malfegor Avatar — Vanguard (MTGO Vanguard, hand +0, life +4):
//
//	"Whenever a creature you control enters, if it was unearthed, it gets
//	 +3/+0.
//	 Whenever a creature you control is exiled, if it was unearthed,
//	 shuffle that card into its owner's library."
//
// Two triggered abilities of a vanguard (CR 902.7, ADR 0232). "It was
// unearthed" is the S9-14 mark (Card.Unearthed): unearth stamps the card
// just before it returns (CR 702.84a), so the enters trigger finds it, and
// the mark is kept by the unearthed permanent's move to exile, so the exile
// trigger finds it on the card there. The +3/+0 has no duration (CR 611.2a)
// and lasts for as long as the creature is that object (CR 400.7). Neither
// condition can change while the object stays where the trigger saw it, so
// the CR 603.4 re-check is the "still that object" check each effect makes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7c26c12-ea89-4938-ad15-9f7b817ac518",
		Name:         "Malfegor Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.CreatureEnteredUnderYourControl(ev, source, lki, g) && g.WasUnearthedForEffect(ev.CardID)
			}, "Malfegor Avatar — the unearthed creature gets +3/+0", malfegorAvatarPump),
			malfegorAvatarShuffle(),
		},
	})
}

func malfegorAvatarPump(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	info, ok := ctx.TriggeringPermanent()
	if !ok || info.Left {
		return nil
	}
	id := item.Trigger.Event.CardID
	if !g.WasUnearthedForEffect(id) {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   id,
		Mods:     []game.Mod{game.ModifyPTMod(3, 0)},
		Duration: g.PinnedTo(game.IndefiniteDuration(), id),
		Label:    "Malfegor Avatar — +3/+0 (it was unearthed)",
	}.Apply(ctx)
}

// malfegorAvatarShuffle is the second ability. A creature you controlled
// left the battlefield for exile (judged on its last-known information,
// CR 603.10a), and the card there carries the unearthed mark. The card the
// trigger saw in exile is stamped on the item, so a card that left exile
// and came back is not shuffled (CR 400.7); the owner's library is shuffled
// either way, as "shuffle it into" does (ShuffleThisCardIntoItsOwnersLibrary).
func malfegorAvatarShuffle() game.TriggeredAbility {
	const label = "Malfegor Avatar — shuffle the unearthed card into its owner's library"
	t := effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.NewZone != game.ZoneExile || ev.CardID == uuid.Nil {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || !effects.LeftAsType(ev, c, "creature") || effects.LeftUnderControlOf(ev, c) != source.Controller {
			return false
		}
		z := g.FindCardZoneForEffect(ev.CardID)
		return z != nil && z.Kind == game.ZoneExile && g.WasUnearthedForEffect(ev.CardID)
	}, label, func(g *game.Game, item *game.StackItem) error {
		id := item.Params.Object.ID
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return nil
		}
		z := g.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneExile || g.ObjectEpochForEffect(id) != item.Params.Object.Epoch {
			return g.ShuffleLibraryForEffect(c.Owner)
		}
		return g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{}, game.KeyedTail{Ref: effects.ThenShuffle, Player: c.Owner})
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}
