package cardsj

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Knight of the Kitchen Sink — Artifact Creature — Cyborg Knight {W}{W}, 2/2
// (Unstable's 12e printing, S82 gap7 f169, #6479):
//
//	"First strike, protection from two-word names
//	 (Nothing with exactly two words in its name (Hyphenated words are one word.) can block, target, deal damage to, or attach to this creature.)"
//
// The words are those of the source's name as the layers give it, a hyphenated word counting as one, so a spell or a permanent with exactly two words in its name
// is stopped, a copy or an ability of one included, and a one-word or three-word name is not.
//
// No simplification.
func init() {
	effects.Register(effects.KnightOfTheKitchenSink("335e72d0-bcc1-4774-8d3d-649675cb9479", "protection from two-word names"))
}
