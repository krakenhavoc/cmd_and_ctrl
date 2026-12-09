package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Innocuous Insect — Creature — Eldrazi Insect {1}{U}{U}, 2/1 (Mystery Booster 2
// playtest, S82 gap7 f039, #6479):
//
//	"Buyback {1}{U} (You may pay an additional {1}{U} as you cast this spell. If
//	 you do, put this card into your hand as it resolves.)
//	 Flash
//	 Flying
//	 When you cast this spell, draw a card."
//
// Flash and flying are printed. Buyback is the shared additional cost (Allay's):
// buyback puts a resolving spell into its owner's hand instead of the graveyard
// (CR 702.27a), so a creature spell, which resolves onto the battlefield, keeps
// its cost option and nothing to replace. The cast trigger is the spell
// itself's (WhenYouCastThisSpell, Abundant Maw's): it resolves above the spell
// and draws whether or not the Insect is countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "78b676ce-4d6e-41eb-acb1-f1f8e9aad85b",
		Name:            "Innocuous Insect",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		OptionalCosts:   []game.AdditionalCost{effects.Buyback("{1}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Innocuous Insect — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
