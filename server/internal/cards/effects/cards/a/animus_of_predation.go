package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Animus of Predation — Creature — Avatar {4}{G}, 4/4 (Conspiracy: Take
// the Crown, #5540):
//
//	"Draft this card face up.
//	 As you draft a card, you may remove it from the draft face up. (It
//	 isn't in your card pool.)
//	 If you removed a creature card with flying from the draft with cards
//	 named Animus of Predation, this creature has flying. The same is
//	 true for first strike, double strike, deathtouch, haste, hexproof,
//	 indestructible, lifelink, menace, reach, and vigilance."
//
// The draft-time lines are C2's draft's (internal/draft, #6102, CR
// 905.2c), which keeps each removed card's type line and printed
// keywords. The keywords are a layer 6 static over the Animus, each one
// given when its controller removed a creature card with it. Outside a
// draft nothing was removed and it is a vanilla 4/4 (#5724's blank
// value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "70ff487d-96b3-4322-9975-59bf3c6b517f",
		Name:         "Animus of Predation",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{effects.KeywordsOfRemovedCreatures("Animus of Predation",
			"flying", "first strike", "double strike", "deathtouch", "haste", "hexproof",
			"indestructible", "lifelink", "menace", "reach", "vigilance")},
	})
}
