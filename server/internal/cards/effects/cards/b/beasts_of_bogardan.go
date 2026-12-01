package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Beasts of Bogardan — Creature — Beast {4}{R}, 3/3 (Legends, S82 OLD batch 872):
//
//	"Protection from red
//	 This creature gets +1/+1 as long as an opponent controls a nontoken white
//	 permanent."
//
// Protection rides PrintedKeywords. The pump is a layer 7c modify on the creature,
// the condition read on every recompute against the opponents of its controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9b0bc2d3-d64b-455a-a258-d3c91892f1a7",
		Name:            "Beasts of Bogardan",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from red"},
		Static: []game.StaticAbility{
			effects.OldB872PumpSelfWhileOpponentControls(effects.OldB872NontokenWhite(), 1, 1,
				"This creature gets +1/+1 as long as an opponent controls a nontoken white permanent."),
		},
	})
}
