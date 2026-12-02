package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dream Chisel — Artifact {2} (Onslaught):
//
//	"Face-down creature spells you cast cost {1} less to cast."
//
// Obscuring Aether's cost modifier: a spell cast face down (morph) is a
// face-down creature spell (CR 708.4), which the query reads off the card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7776c114-c02a-4694-9b9d-00fbfad2d2a2",
		Name:         "Dream Chisel",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Face-down creature spells you cast cost {1} less to cast.", effects.YourSpell(),
				func(q game.CostQuery) bool { return q.Card.FaceDownIsPermanent() }),
		},
	})
}
