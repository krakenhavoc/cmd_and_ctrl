package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gorilla Titan — Creature — Ape {3}{G}{G}, 4/4 (Odyssey, S82 gap batch d014,
// #5613):
//
//	"Trample
//	 This creature gets +4/+4 as long as there are no cards in your graveyard."
//
// Threshold's mirror: a layer 7c self-modifier read live on every recompute,
// applying while the controller's graveyard is empty.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9ce80c55-a995-4226-8506-901f6cf06efc",
		Name:            "Gorilla Titan",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Static:          []game.StaticAbility{effects.OldD014SelfPTWhileYourGraveyardIsEmpty(4, 4)},
	})
}
