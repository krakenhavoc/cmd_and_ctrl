package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// PayloadExiledToGraveyardThenDamageEachOpponent is "put them into their
// owner's graveyard, then this deals that much damage to each opponent"
// (Valakut Exploration's end step, #9881), where "them" are the cards the
// item's Build froze on its Payload. Each one still in exile as it
// resolves is moved (CR 608.2b: one cast in between is not yanked off the
// stack), and the damage counts what actually landed in a graveyard, read
// from the keyed continuation (PutCardsIntoGraveyardKeyedForEffect), not
// counted before the move. Its footprint is
// game.FootprintPayloadExiledToGraveyardDamageEachOpponent.
type PayloadExiledToGraveyardThenDamageEachOpponent struct {
	// Tail is the keyed continuation that deals the damage: a card row's
	// own key (an on-disk identity), built with PayloadLandedDamagesEachOpponent.
	Tail game.TailRef
}

func (s PayloadExiledToGraveyardThenDamageEachOpponent) Apply(ctx *Context) error {
	var stillExiled []uuid.UUID
	for _, id := range ctx.PayloadCards() {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			stillExiled = append(stillExiled, id)
		}
	}
	if len(stillExiled) == 0 {
		return nil
	}
	return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(stillExiled, ctx.ItemTail(s.Tail))
}

func (s PayloadExiledToGraveyardThenDamageEachOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPayloadExiledToGraveyardDamageEachOpponent}, s.Tail.Key() != ""
}

// PayloadLandedDamagesEachOpponent builds the keyed tail that deals each
// opponent damage equal to the number of cards put into a graveyard this
// way, from the item's source.
func PayloadLandedDamagesEachOpponent(key string) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		landed := len(o.IDs)
		if landed == 0 {
			return nil
		}
		return ctx.Game.DamageInstanceForEffect(func() error {
			for _, opp := range ctx.Opponents() {
				if err := ctx.Game.DealDamageToPlayerForEffect(ctx.Source(), opp, landed); err != nil {
					return err
				}
			}
			return nil
		})
	})
}
