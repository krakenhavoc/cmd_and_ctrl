package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chittering Skullspeaker — Creature — Squirrel Warlock {1}{B}, 1/1
// (Alchemy: Bloomburrow; S82 GAP7 batch f188, #6479):
//
//	"Starting intensity 0
//	 When Chittering Skullspeaker enters, cards you own named Chittering
//	 Skullspeaker intensify by 1. Then you draw X cards and lose X life,
//	 where X is Chittering Skullspeaker's intensity."
//
// Intensity is seam S7-14 (game/intensity.go). Every Skullspeaker you own
// in every zone intensifies, this one included, and X is then read off
// this card wherever it is (its intensity is the card's).
//
// No simplification.
func init() {
	const name = "Chittering Skullspeaker"
	effects.Register(effects.Spec{
		OracleID:          "323b642e-d709-4768-a130-30b4389c66e2",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — cards you own named Chittering Skullspeaker intensify by 1, then draw X and lose X life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.IntensifyOwnedNamed{Name: name, N: 1}).Apply(ctx); err != nil {
						return err
					}
					x := effects.SourceIntensity(ctx)
					if x <= 0 {
						return nil
					}
					if err := (effects.DrawCards{Player: item.Controller, N: x}).Apply(ctx); err != nil {
						return err
					}
					return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -x)
				}),
		},
	})
}
