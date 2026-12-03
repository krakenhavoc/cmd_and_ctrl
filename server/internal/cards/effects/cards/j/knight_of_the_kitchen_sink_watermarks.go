package cardsj

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Knight of the Kitchen Sink — Artifact Creature — Cyborg Knight {W}{W}, 2/2
// (Unstable's 12f printing, S82 gap7 f168, #6479):
//
//	"First strike, protection from watermarks
//	 (Nothing with a watermark can block, target, deal damage to, or attach to this creature.)"
//
// The watermark is a fact of the source card's printing
// (game.PrintedFacts.Watermark, S7-10); a source with no printing, or a printing
// with none, is not stopped.
//
// No simplification.
func init() {
	effects.Register(effects.KnightOfTheKitchenSink("d6f8aac5-2c38-4a3b-af84-0d3d26704a98", "protection from watermarks"))
}
