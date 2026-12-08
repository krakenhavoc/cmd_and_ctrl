package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Panglacial Shinobi — Creature — Wurm Ninja {2}{U}, 1/3 (Mystery Booster
// 2 playtest, S82 seam S10-17, #6479):
//
//	"Library ninjutsu {1}{U} ({1}{U}, Shuffle an unblocked attacker you
//	 control into its owner's library: Put this card onto the battlefield
//	 from your library tapped and attacking. Activate only while searching
//	 your library.)
//	 Whenever Panglacial Shinobi deals combat damage to a player, draw a
//	 card."
//
// Library ninjutsu is LibraryNinjutsu: the row functions from the library
// and opens while its owner answers a search of it
// (game/search_activate.go), offered on the search prompt beside a cast
// while searching. The ability goes on the stack above whatever is
// searching; the search goes on, and if it takes the Shinobi the ability
// finds nothing to put (CR 608.2b). The shuffled attacker joins the
// search's candidates when its criteria admit it. The Shinobi attacks
// what the shuffled creature attacked (CR 702.49a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b60ea9f-a9d5-45cd-ac10-dfc443944ffe",
		Name:         "Panglacial Shinobi",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.LibraryNinjutsu("{1}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Panglacial Shinobi — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
