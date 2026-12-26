package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dissatisfied Customer — Creature — Vampire Guest {2}{B}, 2/1 (Unfinity,
// S82 gap7 batch f024):
//
//	"Flying, haste
//	 When this creature enters, roll a six-sided die. If the result is 3 or
//	 less, you lose that much life."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "15cea1c7-2c11-4e33-9b71-9ed94091bcac",
		Name:            "Dissatisfied Customer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Dissatisfied Customer — roll a six-sided die; on a 3 or less you lose that much life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: dissatisfiedCustomerRolled}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var dissatisfiedCustomerRolled = effects.CardTail("dice/dissatisfied-customer", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	if r := effects.DiceResult(o); r >= 1 && r <= 3 {
		return effects.YouLoseLife(r).Apply(ctx)
	}
	return nil
})
