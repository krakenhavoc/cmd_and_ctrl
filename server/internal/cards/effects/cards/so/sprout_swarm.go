package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sprout Swarm — Instant {1}{G} (Future Sight, #5594):
//
//	"Convoke (Your creatures can help cast this spell. Each creature you tap
//	 while casting this spell pays for {1} or one mana of that creature's
//	 color.)
//	 Buyback {3} (You may pay an additional {3} as you cast this spell. If you
//	 do, put this card into your hand as it resolves.)
//	 Create a 1/1 green Saproling creature token."
//
// Convoke is the engine's keyword (Root-Kin Ally's) and buyback is the shared
// additional cost (CR 702.27a); the token is the catalog's Saproling.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "8b33d890-7d67-44a8-a253-e2b171d7ca9d",
		Name:          "Sprout Swarm",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
		TapCost:       effects.Convoke(),
		OptionalCosts: []game.AdditionalCost{effects.Buyback("{3}")},
		OnResolve: effects.ResolveSteps(
			effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: 1},
		),
	})
}
