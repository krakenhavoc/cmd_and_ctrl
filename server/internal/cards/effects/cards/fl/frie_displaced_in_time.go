package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frie, Displaced in Time — Legendary Creature — Human Citizen {U}{B}{R}, 3/3
// (Unknown Event, S82 gap7 batch f058, #6479):
//
//	"Whenever a card is exiled because it was warped, put three time counters on
//	 it. It gains suspend."
//
// The trigger watches EventWarpExiled (game.warpExile), told once the card has
// reached exile, whoever's permanent it was. Kang Prime's GainSuspendForEffect
// puts the three time counters on the exiled card and marks it as given suspend
// (CR 702.62a), which puts the two exile countdown triggers on it: the card's
// owner counts it down on their upkeep and casts it free, with haste, as the last
// counter leaves. The warp recast permission it already carries is untouched.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8932dad-c6ac-4864-9f5d-3bce2e375af9",
		Name:         "Frie, Displaced in Time",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventWarpExiled, effects.AnyPlayer,
				"Frie, Displaced in Time — put three time counters on the exiled card; it gains suspend",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return g.GainSuspendForEffect(item.Controller, ctx.Trigger().Event.CardID, 3)
				}),
		},
	})
}
