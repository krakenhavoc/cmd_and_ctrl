package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Priority Avenger — Creature — Bird Wizard {3}{W}, 3/4 (Mystery Booster 2 playtest, #6479):
//
//	"Flying
//	 Players can't cast instant spells unless a spell or ability is on the stack."
//
// A cast restriction on every player (CR 101.2): an instant spell may be cast
// only while the stack holds something.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c7e42151-ca0a-4079-a1bd-4ce9f764665c",
		Name:            "Priority Avenger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		CastRestrictions: []game.CastRestriction{{
			Label: "Players can't cast instant spells unless a spell or ability is on the stack.",
			Forbids: func(q game.CastQuery) bool {
				return q.Card.IsInstant() && len(q.Game.StackMeta) == 0
			},
		}},
	})
}
