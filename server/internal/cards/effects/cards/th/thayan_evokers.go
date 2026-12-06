package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thayan Evokers — Creature — Human Wizard {2}{U}, 1/1 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f191, #6479):
//
//	"Double team
//	 When Thayan Evokers enters the battlefield, conjure a card named Lightning
//	 Bolt into your hand, then discard a card.
//	 Whenever you conjure one or more cards, put a +1/+1 counter on Thayan
//	 Evokers."
//
// The enters trigger is one conjure and then a discard the player chooses
// (a real prompt, so the Bolt may be the card discarded). One batch of
// conjures is one trigger (CR 603.2c), as Crescendo Conductor's is: the Bolt
// the enters trigger conjures triggers the counter, and so do a duplicate
// double team conjures and any conjure by another card, but only this
// player's conjures.
//
// No simplification.
func init() {
	const label = "Thayan Evokers — conjure a card named Lightning Bolt into your hand, then discard a card"
	conjure := effects.CheckConjure("Thayan Evokers", effects.Conjure{Names: []string{"Lightning Bolt"}, Zone: game.ZoneHand})
	effects.Register(effects.Spec{
		OracleID:        "9649a8ed-0151-40ed-8423-e3234a81300b",
		Name:            "Thayan Evokers",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := conjure.Apply(ctx); err != nil {
					return err
				}
				return effects.DiscardOne(g, item, ctx.Controller())
			}),
			effects.OncePerBatch(effects.On(game.EventConjured,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && ev.Actor == source.Controller
				},
				"Thayan Evokers — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))),
		},
	})
}
