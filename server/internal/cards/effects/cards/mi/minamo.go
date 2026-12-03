package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Minamo — Plane — Kamigawa (Planechase Anthology, S82 gap7, #6479):
//
//	"Whenever a player casts a spell, that player may draw a card.
//	 Whenever chaos ensues, each player may return a blue card from their
//	 graveyard to their hand."
//
// A plane (ADR 0216 §6). The draw belongs to the caster, not to the planar
// controller: Edric's shape, the player read off the cast event's Actor and asked
// as the ability resolves (CR 603.5), through the draw seam so a player a draw
// limit stops is not asked. The chaos ability (CR 311.7) asks each player, in
// turn order from the planar controller, to pick up to one blue card in their
// own graveyard (the color word read through the plane's text, CR 612.2).
//
// No simplification.
func init() {
	const castKey = "Minamo — the player who cast the spell may draw a card"
	effects.Register(effects.Spec{
		OracleID:     "6491f511-87e6-4504-84f5-fe5cf44768d7",
		Name:         "Minamo",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.MayDraw(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventCast},
				Key:     castKey,
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Kind == game.EventCast && ev.Actor != uuid.Nil
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.DrawCards{Player: item.Trigger.Event.Actor, N: 1}.Apply(effects.NewContext(g, item))
				},
				OptionalPrompt: &game.TriggerOptionalPrompt{
					Question: "Minamo — draw a card?",
					Chooser: func(ev game.Event, _ *game.Card, _ *game.Game) uuid.UUID {
						return ev.Actor
					},
				},
			}, 1),
			effects.WheneverChaosEnsues("Minamo — each player may return a blue card from their graveyard to their hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					blue := ctx.TextColor("U")
					for _, p := range minamoSeatsFrom(g, item.Controller) {
						if err := (effects.ReturnChosenFromGraveyard{
							Player:   p.ID,
							Question: "Minamo — you may return a blue card from your graveyard to your hand",
							Match:    func(c game.Card) bool { return c.HasColor(blue) },
							Max:      1,
							ToHand:   true,
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}

// minamoSeatsFrom is the players still in the game in seat order, starting with
// `first`.
func minamoSeatsFrom(g *game.Game, first uuid.UUID) []*game.Player {
	start := 0
	for i, p := range g.Seats {
		if p != nil && p.ID == first {
			start = i
		}
	}
	var out []*game.Player
	for i := range g.Seats {
		if p := g.Seats[(start+i)%len(g.Seats)]; p != nil && !p.Eliminated {
			out = append(out, p)
		}
	}
	return out
}
