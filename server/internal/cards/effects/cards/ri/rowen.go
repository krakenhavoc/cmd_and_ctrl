package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rowen — Enchantment {2}{G}{G} (Visions, #5631):
//
//	"Reveal the first card you draw each turn. Whenever you reveal a basic
//	 land card this way, draw a card."
//
// Inquisitor Eisenhorn's first-draw reveal in its mandatory form: the first
// card its controller draws each turn is revealed (CR 701.20a) as it is
// drawn, and a basic land card among them draws one more card. The extra draw
// is the turn's second, so it is never revealed itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb44f5eb-1c6a-49f0-9751-23d167bf8288",
		Name:         "Rowen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouDrawOnly(effects.On(game.EventDrawCard, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && g.TurnTallyFor(source.Controller).CardsDrawn == 1
			}, "Rowen — reveal the first card you draw each turn", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := item.Trigger.Event.CardID
				c, ok := g.LookupCardForEffect(id)
				if !ok {
					return nil
				}
				if err := (effects.RevealCards{Cards: []uuid.UUID{id}, Reason: "Rowen — reveal the first card you draw each turn"}).Apply(ctx); err != nil {
					return err
				}
				if c.IsLand() && c.HasSupertype("basic") {
					return effects.DrawCards{N: 1}.Apply(ctx)
				}
				return nil
			})),
		},
	})
}
