package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lulu, Wild Hollyphant — Legendary Creature — Elephant Angel {2}{G}{W}, 2/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f088, #6479):
//
//	"Flying
//	 Whenever you attack with one or more other creatures with flying, those
//	 creatures get +2/+2 until end of turn."
//
// The trigger is WheneverYouAttackWithOtherFlyers, which files "those
// creatures" as objects as the declaration settles. As it resolves each that is
// still the same object on the battlefield gets +2/+2 (CR 400.7), the set fixed
// then (CR 611.2c): a creature that arrives later gets nothing, and Lulu herself
// is not among them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "756c1004-e935-4e30-a40a-e74de379143f",
		Name:            "Lulu, Wild Hollyphant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithOtherFlyers("Lulu, Wild Hollyphant — those creatures get +2/+2 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, id := range effects.FlyingAttackersStillThere(g, item) {
						if err := (effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Lulu, Wild Hollyphant — +2/+2"}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
