package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crashing Centaur — Creature — Centaur {4}{G}{G}, 3/4 (Odyssey, S82 gap batch
// d012, #5613):
//
//	"{G}, Discard a card: This creature gains trample until end of turn.
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature gets +2/+2 and has shroud."
//
// The discard is a cost. The threshold lines are live self-modifiers: +2/+2 in
// layer 7c and shroud in layer 6.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d13a9cb1-1c76-4ac1-80d8-3c471753a588",
		Name:         "Crashing Centaur",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.FraThresholdSelfPT(2, 2), effects.FraThresholdSelfKeywords("shroud")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, Discard a card: This creature gains trample until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{"trample"}}},
			Cost:    effects.Plus(effects.ManaCost("{G}"), effects.DiscardACard()),
			Effect:  effects.ThisGainsKeywordUntilEndOfTurn("trample", "Crashing Centaur — trample until end of turn"),
		}},
	})
}
