package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d029_helpers.go — S82 gap batch d029 (#5608). Append-only.

// RevealFirstDrawThenDrawIf is "Reveal the first card you draw each turn.
// Whenever you reveal a <kind> card this way, draw a card." (Primitive
// Etchings): the trigger fires on the controller's first draw of the turn,
// shows that card to the table and draws one more when `drawsAnother` says the
// revealed card qualifies. The extra draw is the turn's second.
func RevealFirstDrawThenDrawIf(name string, drawsAnother func(c game.Card) bool) game.TriggeredAbility {
	label := name + " — reveal the first card you draw each turn"
	return WhenYouDrawOnly(On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return ev.Actor == source.Controller && g.TurnTallyFor(source.Controller).CardsDrawn == 1
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id := item.Trigger.Event.CardID
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return nil
		}
		if err := (RevealCards{Cards: []uuid.UUID{id}, Reason: label}).Apply(ctx); err != nil {
			return err
		}
		if drawsAnother(c) {
			return DrawCards{N: 1}.Apply(ctx)
		}
		return nil
	}))
}
