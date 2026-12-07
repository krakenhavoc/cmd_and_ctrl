package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Super Secret Tech — Artifact {3} (Unhinged, S82 GAP8 g077, S8-39,
// #6479):
//
//	"Premium spells cost {1} less to cast.
//	 Premium creatures get +1/+1."
//
// "Premium" is Unhinged's word for a foil card. Owner answer Q21 (c): a
// deck entry can be marked foil, and the mark is carried into the game as
// a printed fact (game.PrintedFacts.Foil), which both statics read. Both
// apply to every player's premium spells and creatures, as printed. A
// token or a copy has no finish, so it is never premium.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56bb1d43-17cf-420e-8650-eef943a4cb14",
		Name:         "Super Secret Tech",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Premium spells cost {1} less to cast.", effects.PremiumSpell()),
		},
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && target.PrintedFoil()
			}, 1, 1),
		},
	})
}
