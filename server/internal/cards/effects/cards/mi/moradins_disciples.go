package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moradin's Disciples — Creature — Dwarf Cleric {3}{W}, 2/3 (Alchemy
// Horizons: Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"Double team (When this creature attacks, conjure a duplicate into your
//	 hand, then both of them perpetually lose double team.)
//	 Whenever Moradin's Disciples attacks, tap target creature defending
//	 player controls."
//
// Double team is the engine keyword (S7-15, game/double_team.go). The
// attack trigger is Distracting Geist's (DistractingGeistTap): the
// defending player is read off this creature's own attack (CR 506.2a).
// The two are separate attack triggers, ordered by their controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4fb56f53-108e-4cbc-86ad-48d9cfd08e32",
		Name:            "Moradin's Disciples",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Triggered: []game.TriggeredAbility{
			effects.DistractingGeistTap("Moradin's Disciples — tap target creature defending player controls"),
		},
	})
}
