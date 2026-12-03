package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Anguished Recollection — Sorcery {1}{R} (Alchemy: Duskmourn, S82 GAP7
// batch f107, #6479):
//
//	"Discard a card. If you do, seek two cards that don't share a card type
//	 with the discarded card."
//
// The discard is the caster's choice. Only if a card was discarded do two
// seeks (seek.go, seam S7-03) follow, each of a card that shares no card
// type with the discarded card as it is in the graveyard, and the two are
// different cards. An empty hand discards nothing and seeks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d55f4fed-5296-4d5d-a8d6-b1a434874a0e",
		Name:         "Anguished Recollection",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2, Discards: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
				Player:   item.Controller,
				Source:   item.SourceCardID,
				N:        1,
				Question: "Anguished Recollection — discard a card",
			}, anguishedRecollectionDiscarded, nil)
		},
	})
}

var anguishedRecollectionDiscarded = game.RegisterDiscardThen("choose-cards/anguished-recollection-seek",
	func(g *game.Game, r game.DiscardsDone) error {
		cards := r.Discarded.Cards()
		if len(cards) == 0 {
			return nil
		}
		discarded, ok := g.LookupCardForEffect(cards[0])
		if !ok {
			return nil
		}
		shares := effects.SeekShareCardType(discarded)
		return effects.Seek{N: 2, Match: func(c game.Card) bool { return !shares(c) }}.Apply(effects.KeyedContext(g, r.Player, r.Source))
	})
