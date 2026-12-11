package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Force of Rowan — Instant {3}{R}{R} (Unknown Event, S82 gap7 batch f057, #6479):
//
//	"You may pay 1 life and exile a red card from your hand rather than pay this
//	 spell's mana cost.
//	 Copy target instant or sorcery spell. You may choose new targets for the
//	 copy."
//
// Force of Will's pitch alternative cost (both halves are costs, paid with the
// spell on the stack) over Fork's copy of an instant or sorcery spell, with no
// colour change on the copy.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d2653823-04f4-4a6e-86f9-e2cb16ebe587",
		Name:         "Force of Rowan",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		AlternativeCosts: []game.AlternativeCost{
			effects.Pitch(
				"Pay 1 life and exile a red card from your hand",
				1,
				effects.CardInYourHand("a red card from your hand", effects.OfColor("R")),
				"a red card from your hand",
			),
		},
		OnResolve: effects.CmdrB21CopyTheTargetSpell,
	})
}
