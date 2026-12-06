package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Warriors of Tiamat — Creature — Dragon Warrior {4}{R}, 4/2 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f191, #6479):
//
//	"Haste, double team (When this creature attacks, conjure a duplicate into
//	 your hand, then both of them perpetually lose double team.)"
//
// Haste is a printed keyword; double team is the engine keyword (S7-15,
// game/double_team.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c9356f2f-473c-451a-99e3-2d9f4b164ebb",
		Name:            "Warriors of Tiamat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste", game.KeywordDoubleTeam},
	})
}
