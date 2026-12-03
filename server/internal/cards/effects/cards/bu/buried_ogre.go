package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Buried Ogre — Creature — Zombie Ogre {1}{B}{B}{B}, 6/4 (Mystery Booster 2
// playtest, S82 gap7 f173, seam S7-12):
//
//	"You may begin the game with Buried Ogre in your graveyard. If you do,
//	 you lose 1 life."
//
// game.BeginInGraveyard: the card does not say "if it's in your opening
// hand" (the Leylines' CR 103.6 wording), so its owner is asked about each
// copy in their deck before the libraries are shuffled and the opening hands
// drawn, and the deal waits for the answer. A copy put there never reaches
// the library or the opening hand; its owner loses 1 life for each. Once the
// game has begun the line does nothing: a vanilla 6/4.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d21cd679-b25c-4ff7-b65f-d2fd371b35cb",
		Name:             "Buried Ogre",
		Completeness:     effects.CompletenessFull,
		BeginInGraveyard: &game.BeginInGraveyard{LoseLife: 1},
	})
}
