package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bursting Beebles — Creature — Beeble {2}{U}, 2/2 (Unhinged, S82 f161,
// #6479):
//
//	"This creature can't be blocked as long as defending player controls two
//	 or more nonland permanents that share an artist."
//
// A rule over blockers: a creature of the defending player (the only ones
// that can block it) is refused while that player controls two or more
// nonland permanents whose printings credit the same artist
// (game.PrintedFacts, S7-10). A permanent with no printing credits no one.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0575ee9a-1940-4b38-b269-5b806b2b6173",
		Name:         "Bursting Beebles",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), func(g *game.Game, _ uuid.UUID, blocker game.Card) bool {
				return effects.ControlsPermanentsSharingAnArtist(g, blocker.Controller, 2, func(c *game.Card) bool { return !c.IsLand() })
			}, "creatures of a player who controls two or more nonland permanents that share an artist"),
		},
	})
}
