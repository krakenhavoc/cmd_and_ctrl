package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Frozen Aether — Enchantment {3}{U} (Planar Chaos, #5595, S82 gap batch d082):
//
//	"Artifacts, creatures, and lands your opponents control enter tapped."
//
// Loxodon Gatekeeper's replacement (CR 614.12): each opponent's artifacts,
// creatures and lands enter tapped while this is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "32452ccf-88c7-41d6-93e5-15d31f29726d",
		Name:         "Frozen Aether",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.OpponentsArtifactsCreaturesAndLandsEnterTapped("Frozen Aether")},
	})
}
