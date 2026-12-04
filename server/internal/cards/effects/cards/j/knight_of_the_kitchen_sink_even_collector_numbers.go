package cardsj

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Knight of the Kitchen Sink — Artifact Creature — Cyborg Knight {W}{W}, 2/2
// (Unstable's 12b printing, S82 gap7 f169, #6479):
//
//	"First strike, protection from even collector numbers
//	 (Nothing with an even collector number can block, target, deal damage to, or attach to this creature.)"
//
// The collector number is a fact of the source card's printing (game.PrintedFacts.CollectorNumber, S7-10), read by its number part: the leading digits, so "112b"
// is 112 and even. A printing with no collector number, or none that starts with a digit, is neither odd nor even, and a source with no printing is not stopped.
//
// No simplification.
func init() {
	effects.Register(effects.KnightOfTheKitchenSink("ea7aaf0f-0bb3-453f-9a7a-803bad0e77cd", "protection from even collector numbers"))
}
