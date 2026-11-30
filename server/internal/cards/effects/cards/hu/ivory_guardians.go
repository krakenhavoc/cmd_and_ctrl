package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ivory Guardians — Creature — Giant Cleric {4}{W}{W}, 3/3 (Legends, S82 OLD batch 871):
//
//	"Protection from red
//	 Creatures named Ivory Guardians get +1/+1 as long as an opponent controls a
//	 nontoken red permanent."
//
// Protection rides PrintedKeywords. The pump is a layer 7c static over every
// creature named Ivory Guardians, whoever controls it, each judged against the
// opponents of the Guardians whose ability it is (CR 611.3a); tokens don't count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "78171447-1bc8-4588-b427-5b82701324c5",
		Name:            "Ivory Guardians",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from red"},
		Static: []game.StaticAbility{
			effects.OldB871PumpNamedWhileOpponentControls("Ivory Guardians", "R", 1, 1,
				"Creatures named Ivory Guardians get +1/+1 as long as an opponent controls a nontoken red permanent."),
		},
	})
}
