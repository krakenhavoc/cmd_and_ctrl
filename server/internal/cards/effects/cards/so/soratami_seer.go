package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soratami Seer — Creature — Moonfolk Wizard {4}{U}, 2/3 (Betrayers of
// Kamigawa, #5602):
//
//	"Flying
//	 {4}, Return two lands you control to their owner's hand: Discard all the
//	 cards in your hand, then draw that many cards."
//
// Shattered Perception's wheel (the draw reads the discard's count from the
// step record) behind a cost of mana and two lands.
func init() {
	var seer = effects.OldB441DiscardHandThenDrawThatMany("soratami-seer/discarded")
	effects.Register(effects.Spec{
		OracleID:        "7b4ff283-ab2d-4eb2-8bd3-7398e4da0e95",
		Name:            "Soratami Seer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, Return two lands you control to their owner's hand: Discard all the cards in your hand, then draw that many cards.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.ReturnNToHand(2, "two lands you control", effects.Land())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return seer(item, effects.NewContext(g, item))
			},
		}},
	})
}
