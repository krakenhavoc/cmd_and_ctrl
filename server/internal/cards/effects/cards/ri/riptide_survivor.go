package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Survivor — Creature — Human Wizard {2}{U}, 2/1 (Onslaught, S82 gap
// batch c013, #5553):
//
//	"Morph {1}{U}{U}
//	 When this creature is turned face up, discard two cards, then draw three
//	 cards."
//
// You choose the two cards (CR 701.9b; a hand of one or none discards what it
// has and still draws three). The discard is a keyed continuation (Seasoned
// Pyromancer's) that draws the three once the cards have been discarded.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "10a64ae9-919f-4c04-8c8a-cce12554502c",
		Name:             "Riptide Survivor",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{U}{U}")},
		Purpose:          game.Purpose{Draws: 3},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp("Riptide Survivor — discard two cards, then draw three cards", func(g *game.Game, item *game.StackItem) error {
				return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
					Player:   item.Controller,
					Source:   item.SourceCardID,
					N:        2,
					Question: "Riptide Survivor — discard two cards",
					Asked:    game.NewAskedItem(item),
				}, riptideSurvivorDiscarded, nil)
			}),
		},
	})
}

// riptideSurvivorDiscarded is the clause after the discard: draw three. An
// on-disk key: never renamed, never reused.
var riptideSurvivorDiscarded = game.RegisterDiscardThen("choose-cards/riptide-survivor-discarded", func(g *game.Game, r game.DiscardsDone) error {
	if r.Item == nil {
		return nil
	}
	return effects.DrawCards{N: 3}.Apply(effects.NewContext(g, r.Item))
})
