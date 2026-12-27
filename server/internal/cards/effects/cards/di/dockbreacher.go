package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dockbreacher — Creature — Merfolk Pirate {2}{U}, 2/3 (Unknown Event, S82
// gap7 f056, #6479):
//
//	"Flash
//	 If an opponent would create a Treasure token beyond the first one they
//	 create each turn, instead you draw a card."
//
// A CR 701.7b / CR 614 replacement on the creation instruction. The first
// Treasure an opponent creates in a turn is the turn's tally of Treasures
// that have entered under them (the tokens an earlier instruction made
// included), so an instruction that makes three when none came before makes
// the first and replaces the other two: each replaced Treasure is one card
// drawn by Dockbreacher's controller instead.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7e950254-6269-4a02-b416-3a8c144852ce",
		Name:            "Dockbreacher",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventTokenCreated},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventCreateTokens || !g.IsOpponent(src.Controller, ev.TokenController) || ev.TokenController == uuid.Nil {
					return false
				}
				return effects.TreasuresBeyondTheFirst(g, ev, ev.TokenController) > 0
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
				n := effects.TreasuresBeyondTheFirst(g, ev, ev.TokenController)
				effects.RemoveTreasures(ev, n)
				return g.DrawNForEffect(src.Controller, n)
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "If an opponent would create a Treasure token beyond the first one they create each turn, instead you draw a card.",
		}},
	})
}
