package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zur's Weirding — Enchantment {3}{U} (Eighth Edition, S82, #5607):
//
//	"Players play with their hands revealed.
//	 If a player would draw a card, they reveal it instead. Then any other
//	 player may pay 2 life. If a player does, put that card into its owner's
//	 graveyard. Otherwise, that player draws a card."
//
// "Players play with their hands revealed" is every player's hand
// (game.HandRevealEachPlayer, ADR 0199).
//
// The draw replacement applies to every player's draws (CR 614.11): the
// drawer reveals the top card of their library (CR 701.20a), then every
// player but the drawer is offered the 2 life in APNAP order (CR 101.4, the
// keyed any-player offer of ADR 0150) until one pays. A player whose life
// total can't pay 2 life is not able to (CR 119.4). If one pays, the
// revealed card is put into its owner's graveyard, which is not a draw; if
// nobody does, the player draws a card as the modified event
// (DrawDone.DrawModified, CR 614.5), so this Weirding does not apply to that
// draw again and every other draw replacement still may. The draw is parked
// on the offer, so the rest of a multi-card draw waits for each card (CR
// 121.6b) and a table waiting on any player's answer is a restore point.
// With an empty library nothing is revealed, but the offer is still made:
// a payment means nothing is drawn, and otherwise the drawer draws from the
// empty library and loses (CR 704.5b). The drawing player orders the draw
// replacements (CR 616.1).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "c6eaa147-3566-43a9-999a-d58b877496f5",
		Name:          "Zur's Weirding",
		Completeness:  effects.CompletenessFull,
		HandsRevealed: game.HandRevealEachPlayer,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil
			},
			DrawInstead: game.RegisterDrawInstead("zurs-weirding", zursWeirdingInstead),
			Controller: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) uuid.UUID {
				return ev.DrawPlayer
			},
			Label: "Zur's Weirding: reveal the card instead of drawing it; any other player may pay 2 life to put it into the graveyard",
		}},
	})
}

// zursWeirdingInstead reveals the card the player would draw and offers
// every other player the 2 life. The offer's Controller is the drawer, so
// its Opponents filter is "any other player"; the draw rides the offer
// parked, with the revealed card after it.
func zursWeirdingInstead(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	revealed := g.RevealTopOfLibraryForEffect(drawer, source, 1, "Zur's Weirding — reveal the card instead of drawing it")
	carry := append([]uuid.UUID{done.Park(g)}, revealed...)
	pay := effects.LifePayment(2)
	what := "the card"
	if len(revealed) == 1 {
		if c, ok := g.LookupCardForEffect(revealed[0]); ok {
			what = c.Name
		}
	}
	return g.QueueAnyPlayerPaysKeyedForEffect(game.AnyPlayerPaysKeyed{
		Source:       source,
		Controller:   drawer,
		Cost:         pay.Words,
		Action:       pay.Action,
		AcceptLabel:  "Pay 2 life",
		DeclineLabel: "Don't",
		Question:     "Zur's Weirding — pay 2 life to put " + what + " into its owner's graveyard instead of it being drawn?",
		Opponents:    true,
		Then:         zursWeirdingAnswer,
		Carry:        carry,
	})
}

// zursWeirdingAnswer: a payment puts the revealed card into its owner's
// graveyard and the draw is over; nobody paying draws the card. On-disk
// keys.
var (
	zursWeirdingAnswer = game.RegisterAnyPlayerPays("any-player/zurs-weirding",
		func(g *game.Game, r game.AnyPlayerAnswer) error {
			if len(r.Carry) == 0 {
				return nil
			}
			if len(r.Carry) < 2 {
				return game.DrawDoneByID(r.Carry[0]).Run(g)
			}
			return g.PutCardsIntoGraveyardKeyedForEffect(r.Carry[1:2],
				game.KeyedTail{Ref: zursWeirdingMilled, Player: r.Controller, Carry: r.Carry[:1]})
		},
		func(g *game.Game, r game.AnyPlayerAnswer) error {
			if len(r.Carry) == 0 {
				return nil
			}
			return game.DrawDoneByID(r.Carry[0]).DrawModified(g, game.DrawAfterRef{}, r.Source)
		},
		nil)
	zursWeirdingMilled = game.RegisterTail("zurs-weirding/card-to-graveyard", func(g *game.Game, o game.TailOutcome) error {
		if len(o.Tail.Carry) == 0 {
			return nil
		}
		return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
	})
)
