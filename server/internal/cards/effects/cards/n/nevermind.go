package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nevermind — Instant — Arcane, no mana cost (Unknown Event playtest, gap7 f179,
// #6479):
//
//	"(Spells without mana costs can't be played.)
//	 When this spell resolves, discard a card. Then draw a card.
//	 Splice onto Anything {1}{R}"
//
// With no mana cost the card can't be cast by paying one (CR 202.1b,
// game.ErrNoManaCost), so it is only ever spliced. Splice onto Anything
// (game.SpliceOntoAnything, CR 702.47a) takes any spell, a permanent spell
// included; the spliced text runs after the main spell's (CR 702.47b). The
// discard is the player's choice; the draw follows it whether or not a card was
// discarded (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d654eb17-816d-45bd-9551-3abc48f38c00",
		Name:         "Nevermind",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		Splice:       effects.SpliceOntoAnything("{1}{R}"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
				Player:   ctx.Controller(),
				Source:   ctx.Source(),
				N:        1,
				Question: "Nevermind — discard a card",
			}, nevermindDraw, nil)
		},
	})
}

// nevermindDraw is "Then draw a card". An on-disk key: never renamed, never reused.
var nevermindDraw = game.RegisterDiscardThen("choose-cards/nevermind-draw", func(g *game.Game, r game.DiscardsDone) error {
	return g.DrawNForEffect(r.Player, 1)
})
