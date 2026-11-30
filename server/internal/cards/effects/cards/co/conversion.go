package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Conversion — Enchantment {2}{W}{W} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"At the beginning of your upkeep, sacrifice this enchantment unless you
//	 pay {W}{W}.
//	 All Mountains are Plains."
//
// Blood Moon's land-type replacement (CR 305.7) over every Mountain, basic or
// not: each loses its other land types and the abilities they gave, and is a
// Plains instead, tapping for {W}. "Mountain" and "Plains" are words of this
// card's text (CR 612.2). The upkeep clause is the shared pay-or-sacrifice
// trigger, asked of the controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a24e05fb-dffb-4400-b4ca-22fdde45e7a7",
		Name:         "Conversion",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.SetsBasicLandType(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsLand() && source != nil && target.HasSubtype(source.TextSubtype("Mountain"))
			}, nil, []string{"Plains"}), "All Mountains are Plains."),
		},
		Triggered: []game.TriggeredAbility{
			effects.OldB848UpkeepPayOrSacrifice("Conversion", "{W}{W}"),
		},
	})
}
