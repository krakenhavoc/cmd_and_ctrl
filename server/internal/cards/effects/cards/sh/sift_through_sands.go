package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sift Through Sands — Instant — Arcane {1}{U}{U} (Champions of Kamigawa,
// #5603):
//
//	"Draw two cards, then discard a card.
//	 If you've cast a spell named Peer Through Depths and a spell named Reach
//	 Through Mists this turn, you may search your library for a card named The
//	 Unspeakable, put it onto the battlefield, then shuffle."
//
// The discard is a keyed prompt opened once both draws have resolved, and the
// conditional search is its continuation, so it comes after the discard as
// printed. The condition is read off this turn's cast events as the search
// begins; "may search" is the optional search prompt.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f5978a6-40c2-49df-8277-48a6d4f6f23e",
		Name:         "Sift Through Sands",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2, Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.DrawNThenForEffect(item.Controller, 2, game.DrawThen{Ref: siftThroughSandsDraw, Player: item.Controller, Source: item.SourceCardID, N: 1})
		},
	})
}

var siftThroughSandsDraw = game.RegisterDrawThen("draw-then/old-d118-sift-through-sands", func(g *game.Game, d game.DrawThen) error {
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   d.Player,
		Source:   d.Source,
		N:        1,
		Question: "Sift Through Sands — discard a card",
	}, siftThroughSandsSearch, nil)
})

var siftThroughSandsSearch = game.RegisterDiscardThen("choose-cards/old-d118-sift-through-sands", func(g *game.Game, r game.DiscardsDone) error {
	if !effects.OldB605CastASpellNamed(g, r.Player, "Peer Through Depths") || !effects.OldB605CastASpellNamed(g, r.Player, "Reach Through Mists") {
		return nil
	}
	return effects.SearchLibrary{
		Player:    r.Player,
		Predicate: func(c game.Card) bool { return c.Name == "The Unspeakable" },
		Dest:      game.ZoneBattlefield,
		Limit:     1,
		Shuffle:   true,
		Optional:  true,
		Source:    r.Source,
		Reason:    "Sift Through Sands — a card named The Unspeakable",
	}.Apply(effects.KeyedContext(g, r.Player, r.Source))
})
