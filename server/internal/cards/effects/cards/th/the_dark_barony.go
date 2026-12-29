package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Dark Barony — Plane — Ulgrotha (Planechase Anthology):
//
//	"Whenever a nonblack card is put into a player's graveyard from
//	 anywhere, that player loses 1 life.
//	 Whenever chaos ensues, each opponent discards a card."
//
// "A card" is never a token. The four routes into a graveyard each emit one
// event (a zone move, a mill, a discard, a countered spell), as
// ThisWasPutIntoAGraveyardFromAnywhere lists them, and the card is judged
// as it sits in the graveyard: the player who loses life is its owner.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5503c308-560d-4d5f-a86a-4b06d9947ddc",
		Name:         "The Dark Barony",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.OnAny(effects.S82OldB721CardPutIntoYourGraveyardEvents, theDarkBaronyNonblackCardArrived,
				"The Dark Barony — that player loses 1 life",
				effects.TheCardsOwnerLosesLife(1))),
			effects.WheneverChaosEnsues("The Dark Barony — each opponent discards a card", effects.EachOpponentDiscardsOne),
		},
	})
}

func theDarkBaronyNonblackCardArrived(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventCounterSpell:
		if ev.Target != ev.CardID {
			return false
		}
	case game.EventZoneMove, game.EventMill, game.EventDiscardCard:
		if ev.NewZone != game.ZoneGraveyard || ev.OldZone == game.ZoneGraveyard {
			return false
		}
	default:
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || c.IsToken() || c.HasColorWord("B") {
		return false
	}
	p := g.PlayerByIDForEffect(c.Owner)
	return p != nil && p.Graveyard.Contains(ev.CardID)
}
