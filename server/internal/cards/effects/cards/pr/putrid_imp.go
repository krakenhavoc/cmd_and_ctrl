package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Putrid Imp — Creature — Zombie Imp {B}, 1/1 (Torment, #5612):
//
//	"Discard a card: This creature gains flying until end of turn.
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +1/+1 and can't block."
//
// The discard is the cost (CR 602.2b). The threshold pair is Frightcrawler's:
// a layer 7c self-modifier and a "can't block" restriction, both read live.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7192ff07-9a84-49ad-a40c-ce255ce21544",
		Name:         "Putrid Imp",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.FraThresholdSelfPT(1, 1), effects.ThresholdSelfCantBlock()},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: This creature gains flying until end of turn.",
			Cost:    effects.DiscardACard(),
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{"flying"}}},
			Effect:  effects.ThisGainsKeywordUntilEndOfTurn("flying", "Putrid Imp — flying until end of turn"),
		}},
	})
}
