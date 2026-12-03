package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wish Good Luck — Sorcery {R}{G} (Alchemy: Aetherdrift, S82 GAP7 f094,
// #6479):
//
//	"Create a Food token.
//	 Create a tapped Treasure token.
//	 Create a 3/2 colorless Vehicle artifact token with crew 1."
//
// Three untargeted token instructions in printed order: the stock Food and
// Treasure (the Treasure enters tapped), and Mu Yanling's 3/2 Vehicle with
// crew 1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "31f8dd0d-2495-4c37-a103-96f21164bda8",
		Name:         "Wish Good Luck",
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			effects.CreateToken{Template: effects.FoodToken(), N: 1},
			effects.CreateTokenAdvanced{Spec: effects.Token(effects.TreasureToken()).EntersTapped(), N: 1},
			effects.CreateToken{Template: effects.VehicleCrew1Token(), N: 1},
		),
	})
}
