package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cephalid Sage — Creature — Octopus {3}{U}, 2/3 (Eternal Masters, S82 gap
// batch c010, #5542):
//
//	"Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature has "When this creature enters, draw three cards, then
//	 discard two cards.""
//
// The granted enters ability exists only if the graveyard held seven cards as
// the Sage entered (ThresholdEntersTrigger); the three draws land before the
// discard prompt, so a drawn card is a legal discard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29182a24-3bdb-4fd0-8a1d-a196340c0858",
		Name:         "Cephalid Sage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3, Discards: 2},
		Triggered: []game.TriggeredAbility{
			effects.ThresholdEntersTrigger("Cephalid Sage — draw three cards, then discard two cards",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DrawThenDiscard(g, item.Controller, item.SourceCardID, 3, 2, "")
				}),
		},
	})
}
