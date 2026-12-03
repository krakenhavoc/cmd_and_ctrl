package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lulu, Vengeful Hollyphant — Legendary Creature — Elephant Angel {2}{W}{B}, 2/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"Flying
//	 Whenever you attack with one or more other creatures with flying, each
//	 opponent loses that much life and you gain that much life."
//
// The trigger is WheneverYouAttackWithOtherFlyers; "that much" is the number of
// other creatures with flying that attacked, counted as the declaration
// settled: each opponent loses it and you gain it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f8e6c53b-6de1-4747-8e32-0bb273b12141",
		Name:            "Lulu, Vengeful Hollyphant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithOtherFlyers("Lulu, Vengeful Hollyphant — each opponent loses that much life and you gain that much life",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.FlyingAttackers(item)
					if n <= 0 {
						return nil
					}
					if err := effects.EachOpponentLosesLifeNow(g, item, n); err != nil {
						return err
					}
					return effects.GainLife{Amount: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
