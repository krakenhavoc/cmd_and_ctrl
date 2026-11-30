package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b891_helpers.go — Arabian Nights, batch 891 (#5641).

// DrawRevealDiscardNonlandThen registers the continuation of "draw a card and
// reveal it. If it isn't a land card, discard it" under key: the card drawn is
// the one the player's draw tally grew by (D.N is its length before the draw),
// so a draw that was replaced, or came from an empty library, reveals and
// discards nothing. The card is revealed, and unless it is a land card (a token
// is not a card, CR 108.2) it is discarded; a land stays in hand. The key is an
// on-disk identity: never renamed, never reused.
func DrawRevealDiscardNonlandThen(key, reason string) game.DrawThenRef {
	return game.RegisterDrawThen(key, func(g *game.Game, d game.DrawThen) error {
		drawn := g.DrawnThisTurn[d.Player]
		if len(drawn) <= d.N {
			return nil
		}
		id := drawn[len(drawn)-1]
		card, ok := g.LookupCardForEffect(id)
		if !ok {
			return nil
		}
		g.RevealForEffect(game.RevealSpec{Player: d.Player, Source: d.Source, Reason: reason, Cards: []uuid.UUID{id}})
		if card.IsLand() {
			return nil
		}
		return g.DiscardCardsKeyedForEffect(d.Player, []uuid.UUID{id}, d.Source, game.KeyedTail{})
	})
}

// DrawRevealDiscardNonlandEffect is the resolution of an ability that draws a
// card with `then` (DrawRevealDiscardNonlandThen) as its continuation.
func DrawRevealDiscardNonlandEffect(then game.DrawThenRef) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		player := item.Controller
		return g.DrawNThenForEffect(player, 1, game.DrawThen{
			Ref:    then,
			Player: player,
			Source: item.SourceCardID,
			N:      len(g.DrawnThisTurn[player]),
		})
	}
}
