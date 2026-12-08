package cardsj

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Knight of the Kitchen Sink — Artifact Creature — Cyborg Knight {W}{W}, 2/2
// (Unstable's "loose lips" printing, S82 GAP9 h042, owner answer Q25 (b),
// #6479):
//
//	"First strike, protection from loose lips
//	 (Nothing with an open mouth in its artwork can block, target, deal
//	 damage to, or attach to this creature.)"
//
// "An open mouth in its artwork" is the Scryfall Tagger slug open-mouth, read
// from the checked-in art tags (cards/art_tags.json) for the source's
// printing, the face that is up, or, for a token, the printing it is drawn
// with; a token with no printed art has nothing in its art. An artwork whose
// tags are unknown is not stopped (game.ProtectionQualityArtTag).
//
// No simplification.
func init() {
	effects.Register(effects.KnightOfTheKitchenSink("2e4009bf-6afc-43b6-8812-1f1d3b20d8e2", "protection from loose lips"))
}
