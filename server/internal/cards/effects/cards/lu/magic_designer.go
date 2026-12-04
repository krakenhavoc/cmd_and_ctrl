package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magic Designer — Creature — Human Gamer {2}, 2/2 (Unknown Event, S82 gap7 f164,
// #6479):
//
//	"When Magic Designer enters the battlefield, look at the top 10 cards of your
//	 library. You may reveal a playtest card from among them and put it into your
//	 hand, then put the rest on the bottom of your library in a random order."
//
// A playtest card is a fact of the card's printing (game.PrintedFacts, S7-10).
// The take is Adaptive Omnitool's: one optional pick, revealed, the rest on the
// bottom in a random order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c996399-29e5-463a-af70-36856863bce9",
		Name:         "Magic Designer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Magic Designer — look at the top 10 cards, you may reveal a playtest card and put it into your hand, the rest on the bottom in a random order",
				func(g *game.Game, item *game.StackItem) error {
					return effects.TakeFromLibraryToHand{
						Player:   item.Controller,
						Cards:    g.LookAtTopOfLibraryForEffect(item.Controller, 10),
						Match:    effects.PlaytestPrinting(),
						Max:      1,
						Optional: true,
						Label:    "Magic Designer — you may reveal a playtest card from among them and put it into your hand",
						Key:      effects.TakeRevealRestBottomRandom,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
