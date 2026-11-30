package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gaea's Avenger — Creature — Treefolk {1}{G}{G}, 1+*/1+* (Antiquities, S82 OLD b888, #5640):
//
//	"Gaea's Avenger's power and toughness are each equal to 1 plus the number of artifacts your
//	 opponents control."
//
// A layer 7a characteristic-defining ability (CR 604.3) over every artifact another player controls, read on
// every layer pass.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a4b60080-3f80-4aeb-8bd9-7953e77aaf75",
		Name:         "Gaea's Avenger",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.OldB888GaeasAvengerPT()},
	})
}
