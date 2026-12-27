package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sune's Intervention — Instant {4}{W}{W} (Historic Horizons, S82 GAP7
// batch f104, #6479):
//
//	"Choose one or more —
//	 • Create two 2/2 white Knight creature tokens.
//	 • Seek a nonland permanent card with mana value 3 or less.
//	 • Destroy target artifact.
//	 • Destroy target enchantment.
//	 • Target player gains 3 life."
//
// Each bullet at most once, in printed order (CR 700.2). The seek is
// effects.Seek (seam S7-03): one card of the library at random that is a
// permanent card (CR 110.4) other than a land, with mana value 3 or less,
// into the hand; nothing when none matches. The destroy bullets are
// Titan of Industry's, and a bullet whose target has become illegal does
// nothing while the others still happen (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2728b2d4-a207-4a2a-aa66-4d9c8865b26d",
		Name:         "Sune's Intervention",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOneOrMore(
			effects.ModeWithPurpose(effects.ModeSteps("Create two 2/2 white Knight creature tokens.", nil,
				effects.CreateToken{Template: effects.TokenCard("2/2 white Knight"), N: 2}),
				game.Purpose{Tokens: 2, CreatureTokens: 2}),
			effects.ModeWithPurpose(effects.ModeSteps("Seek a nonland permanent card with mana value 3 or less.", nil,
				effects.Seek{N: 1, Match: sunesInterventionSeeks}),
				game.Purpose{Tutors: 1}),
			effects.ModeDoing("Destroy target artifact.", effects.TargetPermanent("target artifact", effects.Artifact()), effects.TitanOfIndustryDestroy),
			effects.ModeDoing("Destroy target enchantment.", effects.TargetPermanent("target enchantment", effects.Enchantment()), effects.TitanOfIndustryDestroy),
			effects.ModeWithPurpose(effects.ModeSteps("Target player gains 3 life.", effects.TargetPlayer("target player"), effects.S82F104ModeTargetPlayerGainsLife(3)), effects.ForTargets(game.TargetPurpose{Slot: 0, LifeGain: 3})),
		),
	})
}

// sunesInterventionSeeks is "a nonland permanent card with mana value 3 or
// less".
func sunesInterventionSeeks(c game.Card) bool {
	return c.IsPermanent() && !c.IsLand() && c.ManaValue() <= 3
}
