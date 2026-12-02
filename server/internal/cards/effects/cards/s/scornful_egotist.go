package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scornful Egotist — Creature — Human Wizard {7}{U}, 1/1 (Scourge, S82 gap
// batch d029, #5608):
//
//	"Morph {U}"
//
// Morph is the keyword's declaration (CR 702.37); the face-down 2/2 and the
// turn-face-up special action are the engine's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "455cbf35-f340-4f1f-a331-5b082c9034ec",
		Name:             "Scornful Egotist",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
	})
}
