package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tanglewalker — Creature — Dryad {2}{G}, 2/2 (Darksteel, #5605):
//
//	"Each creature you control can't be blocked as long as defending player
//	controls an artifact land."
//
// A block rule on every creature its controller controls, itself included,
// read as each block is declared (CR 509.1b): the player the attacker attacks
// (or the controller of the planeswalker or battle it attacks) controls a
// permanent that is both an artifact and a land, by effective type. It is not
// artifact landwalk (CR 702.14): the creatures gain no keyword, so an effect
// that lets creatures block "as though they didn't have landwalk" does not
// reach it.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00e9c357-5d0b-45cc-a5fd-70ac1f327d28",
		Name:         "Tanglewalker",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedWhile(effects.OnMatching(effects.And(effects.Creature(), effects.YouControl())),
				tanglewalkerDefenderControlsAnArtifactLand),
		},
	})
}

// tanglewalkerDefenderControlsAnArtifactLand is "as long as defending player
// controls an artifact land", read of the attacker.
func tanglewalkerDefenderControlsAnArtifactLand(g *game.Game, _ uuid.UUID, attacker game.Card) bool {
	defender := effects.DefendingPlayerOfAttacker(g, attacker)
	if defender == uuid.Nil {
		return false
	}
	return effects.CountControlled(g, defender, func(c game.Card) bool { return c.IsArtifact() && c.IsLand() }) > 0
}
