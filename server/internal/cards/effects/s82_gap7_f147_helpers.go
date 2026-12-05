package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f147_helpers.go — shared bodies for S82 GAP7 batch f147 (#6479).

// SpellRefersToArtifactsOrContraptions passes on a spell whose printed
// rules text uses the word artifact or Contraption (Kindly Cognician), as
// the deck importer read it (game.RefersToArtifactsOrContraptions).
func SpellRefersToArtifactsOrContraptions() CostPredicate {
	return func(q game.CostQuery) bool { return game.RefersToArtifactsOrContraptions(q.Card) }
}
