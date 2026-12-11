package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stonecloaker — Creature — Gargoyle {2}{W}, 3/2 (Duel Decks: Ajani vs. Nicol
// Bolas, S82 gap batch c014, #5555):
//
//	"Flash
//	 Flying
//	 When this creature enters, return a creature you control to its owner's
//	 hand.
//	 When this creature enters, exile target card from a graveyard."
//
// Two enters triggers, one each. The return is Whitemane Lion's: a choice made
// as it resolves, not a target, and Stonecloaker itself is always a candidate
// (a real, printed line). The exile is Mirror Golem's target without the "may":
// a card from any graveyard, exiled if it is still there as it resolves (CR
// 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b2d597f4-162f-4adc-9dc9-6d44815b7a68",
		Name:            "Stonecloaker",
		Purpose:         game.Purpose{Answers: game.AnswerSurvive | game.AnswerGraveyard | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Stonecloaker — return a creature you control", effects.Do(effects.ReturnOneYouControl{
				Match:    effects.MatchCreature,
				Question: "Stonecloaker — return a creature you control to its owner's hand",
			})),
			effects.Targeting(
				effects.WhenThisEnters("Stonecloaker — exile target card from a graveyard", effects.ExileTargetCards),
				effects.TargetCardInGraveyard("target card from a graveyard")),
		},
	})
}
