package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tiefling Outcasts — Creature — Tiefling Peasant {R}, 1/1 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f191, #6479):
//
//	"Double team (When this creature attacks, conjure a duplicate into your
//	 hand, then both of them perpetually lose double team.)
//	 Other Demons, Devils, Imps, and Tieflings you control get +1/+0."
//
// Double team is the engine keyword (S7-15). The lord is a TribalAnthem over
// the four creature types, read through the layered view and excluding the
// Outcasts themselves; the duplicate is a Tiefling too, so it is a lord of
// the others just the same.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4988fd7c-49a7-4022-b0d9-fe1f53dcda75",
		Name:            "Tiefling Outcasts",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Demon", "Devil", "Imp", "Tiefling"}, Others: true, YoursOnly: true}, 1, 0),
		},
	})
}
