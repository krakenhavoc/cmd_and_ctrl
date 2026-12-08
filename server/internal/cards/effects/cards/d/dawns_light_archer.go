package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dawn's Light Archer — {2}{G} Creature — Elf Archer 4/2 (Lorwyn
// Eclipsed, #4458):
//
//	"Flash
//	 Reach"
//
// Both keywords ride PrintedKeywords, as Long-Bodied Grey Dog's do: flash
// lets it be cast any time you could cast an instant, and reach lets it
// block creatures with flying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1f2d1de6-42e0-4f45-b43d-ce4980146469",
		Name:            "Dawn's Light Archer",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "reach"},
	})
}
