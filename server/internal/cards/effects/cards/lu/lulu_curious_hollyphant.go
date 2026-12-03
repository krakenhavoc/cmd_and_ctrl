package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lulu, Curious Hollyphant — Legendary Creature — Elephant Angel {2}{W}{U}, 2/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f087, #6479):
//
//	"Flying
//	 Whenever you attack with one or more other creatures with flying, draw that
//	 many cards, then discard a card."
//
// The trigger is WheneverYouAttackWithOtherFlyers; the draws land first so a
// drawn card can be discarded, and the discard is your choice (the loot's own
// helper, DrawThenDiscard).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "34524530-250e-4fab-b363-d2176d0061e0",
		Name:            "Lulu, Curious Hollyphant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithOtherFlyers("Lulu, Curious Hollyphant — draw that many cards, then discard a card",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DrawThenDiscard(g, item.Controller, item.SourceCardID, effects.FlyingAttackers(item), 1, "")
				}),
		},
	})
}
