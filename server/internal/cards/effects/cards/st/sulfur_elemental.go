package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sulfur Elemental — Creature — Elemental {2}{R}, 3/2 (Planar Chaos, S82, #5595):
//
//	"Flash
//	 Split second
//	 White creatures get +1/-1."
//
// Flash and split second are printed keywords; the third line is Bad Moon's
// shape as a layer 7c anthem over every white creature, either player's and
// the Elemental's own (it is red, so the line never touches it unless
// something makes it white).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "60e6a140-c7fb-4fbe-bd74-6bbb925080e7",
		Name:            "Sulfur Elemental",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "split second"},
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.HasColor(source.TextColor("W"))
			}, 1, -1),
		},
	})
}
