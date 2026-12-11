package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Triumphant Getaway — Enchantment {1}{U}{B}{R} (Alchemy: Outlaws of
// Thunder Junction):
//
//	"Flash
//	 When Triumphant Getaway enters, heist target opponent's library twice.
//	 Whenever you cast a spell you don't own, each opponent loses 2 life and
//	 you gain 2 life."
//
// "Twice" is two heists of the one target (heist.go, S7-05), the second
// waiting for the first one's pick, so it looks at three random nonland
// cards of what is left. The cast trigger reads the spell's owner.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c822665a-b577-4e20-802a-18dbcd29cce8",
		Name:            "Triumphant Getaway",
		Purpose:         game.Purpose{Answers: game.AnswerValue},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Triumphant Getaway — heist target opponent's library twice", effects.Do(effects.HeistTwice()...)),
				effects.HeistTargetOpponent(),
			),
			effects.WheneverYouCast(effects.HeistSpellYouDontOwn(), "Triumphant Getaway — each opponent loses 2 life and you gain 2 life",
				effects.Do(effects.EachOpponentLosesLife{N: 2}, effects.GainLife{Amount: 2})),
		},
	})
}
