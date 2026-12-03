package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lizardfolk Librarians — Creature — Lizard {3}{U}, 2/4 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"Double team (When this creature attacks, conjure a duplicate into your
//	 hand, then both of them perpetually lose double team.)
//	 When Lizardfolk Librarians enters the battlefield, scry 2."
//
// Double team is the engine keyword (S7-15, game/double_team.go); the
// entry scry is the footprinted Scry primitive.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f3415dda-2800-4f25-b46d-fcb07e18c0cb",
		Name:            "Lizardfolk Librarians",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Scry: 2},
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lizardfolk Librarians — scry 2", effects.Do(effects.Scry{N: 2})),
		},
	})
}
