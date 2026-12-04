package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// That's Enough Slices — Phenomenon (Unknown Event playtest, GAP7 seams
// S7-01 and S7-02, #6479):
//
//	"When you encounter this phenomenon, each player creates a Pizza
//	 token. If that player has the least life or is tied for the least
//	 life, they create two Pizza tokens instead. (A Pizza token is a Food
//	 artifact with "{2}, {T}, Sacrifice this token: You gain 6 life.")
//	 (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). The life totals are read once
// as the ability resolves; each player, in turn order from the active
// player, creates one Pizza, or two if they have the least life or are
// tied for it. The engine planeswalks away once it has resolved.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "701361ae-d3c0-4fba-bccd-2f2464911c6f",
		Name:         "That's Enough Slices",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("That's Enough Slices — each player creates a Pizza token, two for the least life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					least := effects.PlayersTiedForLeastLife(g)
					for _, seat := range effects.ApnapLivingSeats(g) {
						n := 1
						if least[seat] {
							n = 2
						}
						if err := (effects.CreateToken{Controller: seat, Template: effects.S702PizzaToken(), N: n}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
