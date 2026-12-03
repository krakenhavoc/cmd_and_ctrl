package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Artful Looter — Creature — Human Wizard {2}{U}, 1/2 (Unhinged, S82 f160,
// #6479):
//
//	"{T}: Draw a card, then discard a card.
//	 Whenever a permanent that shares an artist with another permanent you
//	 control enters, untap this creature."
//
// The artist is the one its printing credits (game.PrintedFacts, S7-10). The
// entering permanent may be anyone's: it is its artist that must match a
// different permanent the Looter's controller controls, checked as it
// enters. A permanent with no printing (a token) shares none.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "68097fd5-b2c4-4542-a07e-4e51bcfccdc6",
		Name:         "Artful Looter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Draw a card, then discard a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1, Discards: 1},
			Cost:    effects.TapCost(),
			Effect:  func(g *game.Game, item *game.StackItem) error { return effects.LootOne(g, item, 1) },
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.SharesAnArtistWithAnotherPermanentYouControl(g, c, source.Controller)
			}, "Artful Looter — untap this creature", effects.UntapThisPermanentEffect),
		},
	})
}
