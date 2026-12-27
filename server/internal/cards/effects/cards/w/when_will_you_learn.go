package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// When Will You Learn? — Scheme (Duskmourn Commander, GAP7 batch f217, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent exiles the top card of
//	 their library. You may cast any number of spells from among cards exiled
//	 this way without paying their mana costs."
//
// The top card of each opponent's library is exiled together as one event
// (CR 614 window); once they have settled, the archenemy is offered a free
// cast of each card that really reached exile, one answer per card until they
// decline or none is left (Dance with Calamity's grant). A land is never
// offered (it is played, not cast); every card not cast stays in exile.
//
// No simplification.
func init() {
	const name = "When Will You Learn?"
	effects.Register(effects.Spec{
		OracleID:     "7919049b-2e4d-4a00-9754-52eff40575a7",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent exiles the top card of their library; you may cast any number of spells from among them free",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var tops []uuid.UUID
					for _, seat := range effects.ApnapLivingSeats(g) {
						if !g.IsOpponent(item.Controller, seat) {
							continue
						}
						if p := g.PlayerByIDForEffect(seat); p != nil && p.Library != nil && len(p.Library.Cards) > 0 {
							tops = append(tops, p.Library.Cards[len(p.Library.Cards)-1].InstanceID)
						}
					}
					if len(tops) == 0 {
						return nil
					}
					return g.ExileCardsKeyedForEffect(tops, ctx.ItemTail(whenWillYouLearnCast))
				}),
		},
	})
}

// whenWillYouLearnCast is the "you may cast": a free cast offered for each
// card that reached exile. An on-disk key: never renamed, never reused.
var whenWillYouLearnCast = effects.CardTail("tail/when-will-you-learn-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	effects.GrantFreeCasts(ctx.Game, ctx.Controller(), ctx.Source(), "When Will You Learn?", game.TimingFlash, game.LapseStaysInExile, o.IDs)
	return nil
})
