package cardsj

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Knight of the Kitchen Sink — Artifact Creature — Cyborg Knight {W}{W}, 2/2
// (Unstable's 12d printing, S82 gap7 f168, #6479):
//
//	"First strike, protection from odd collector numbers
//	 (Nothing with an odd collector number can block, target, deal damage to, or attach to this creature.)"
//
// The collector number is a fact of the source card's printing
// (game.PrintedFacts.CollectorNumber, S7-10), read by its number part: the
// leading digits, so "113e" is 113 and odd. A printing with no collector number,
// or none that starts with a digit, is neither odd nor even, and a source with
// no printing is not stopped.
//
// No simplification.
func init() {
	effects.Register(effects.KnightOfTheKitchenSink("f3819ef2-8ed5-431e-8eff-2477bc496dac", "protection from odd collector numbers"))
}
