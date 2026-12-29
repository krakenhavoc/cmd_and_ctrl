package cardsv

import (
	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Veteran Ghoulcaller — Creature — Human Rogue {1}{B}, 2/2 (Alchemy:
// Innistrad: Midnight Hunt; S82 GAP7 batch f186, #6479):
//
//	"Menace
//	 Whenever a card in your graveyard is put into your hand, conjure a
//	 duplicate of that card into your hand."
//
// "Put into your hand from your graveyard" is any move of a card from your
// graveyard to your hand (a return, a "put it into your hand"): one event
// per card and one trigger each. A graveyard holds only its owner's cards
// (CR 400.3), so the card is mine. The duplicate (S7-13) is that card's
// printed card and perpetual changes; it is conjured, not put into the
// hand from the graveyard, so it does not trigger the ability again.
//
// No simplification.
func init() {
	const label = "Veteran Ghoulcaller — conjure a duplicate of that card into your hand"
	dup := effects.On(game.EventZoneMove, veteranGhoulcallerFromGraveyard, label,
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, item.Params.Object.ID)
			return err
		})
	dup.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:        "95886816-e0b7-40a6-a631-6ba62ccc54cb",
		Name:            "Veteran Ghoulcaller",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered:       []game.TriggeredAbility{effects.GraveyardMovesOnly(dup)},
	})
}

// veteranGhoulcallerFromGraveyard is "a card in your graveyard is put into
// your hand": a card its owner (the source's controller) had in their
// graveyard moved to their hand.
func veteranGhoulcallerFromGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.OldZone != game.ZoneGraveyard || ev.NewZone != game.ZoneHand || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Owner == source.Controller
}
