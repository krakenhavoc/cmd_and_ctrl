package cardsj

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Knight of the Kitchen Sink — Artifact Creature — Cyborg Knight {W}{W}, 2/2
// (Unstable's 12a printing, S82 gap7 f168, #6479):
//
//	"First strike, protection from black borders
//	 (Nothing with a black border can block, target, deal damage to, or attach to this creature.)"
//
// The border is a fact of the source card's printing
// (game.PrintedFacts.BorderColor, S7-10), kept for a source that has left the
// battlefield: a token, a copy of a card and the ability of one have no printing
// and so no border, and a silver-, white- or gold-bordered card is not stopped.
//
// No simplification.
func init() {
	effects.Register(effects.KnightOfTheKitchenSink("849dd2f2-c89a-46fb-bb89-7c506e9f7e82", "protection from black borders"))
}
