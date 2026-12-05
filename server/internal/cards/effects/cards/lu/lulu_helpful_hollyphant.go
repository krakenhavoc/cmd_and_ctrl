package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lulu, Helpful Hollyphant — Legendary Creature — Elephant Angel {2}{W}{W}, 2/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f087, #6479):
//
//	"Flying
//	 Whenever you attack with one or more other creatures with flying, you gain
//	 twice that much life."
//
// The trigger is WheneverYouAttackWithOtherFlyers; "that much" is the number of
// other creatures with flying that attacked, counted as they were declared, and
// you gain twice it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "49f6e521-0624-4906-b88d-8a52d625e541",
		Name:            "Lulu, Helpful Hollyphant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithOtherFlyers("Lulu, Helpful Hollyphant — you gain twice that much life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Amount: 2 * effects.FlyingAttackers(item)}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
