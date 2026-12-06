package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A Display of My Dark Power — Scheme (Archenemy: Nicol Bolas, GAP7 batch f218,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, until your next turn, whenever a
//	 player taps a land for mana, that player adds one mana of any type that
//	 land produced."
//
// A triggered mana ability (CR 605.1b) set up for a duration: the Selesnya Loft
// Gardens / Bubbling Muck record read for any land of any player (not only the
// archenemy's), adding one mana of any type the land produced to whoever
// tapped it, and lasting until the archenemy's next turn begins. Not tied to
// the scheme, which goes to the bottom of its deck at once.
//
// No simplification.
func init() {
	const name = "A Display of My Dark Power"
	effects.Register(effects.Spec{
		OracleID:     "156107a0-1657-4d04-904c-f8d19df32ff8",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — until your next turn, whenever a player taps a land for mana, that player adds one mana of any type that land produced",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					d := effects.DurationUntilYourNextTurn(ctx, item.Controller)
					g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
						Controller:     item.Controller,
						SourceCardID:   item.SourceCardID,
						Label:          name + " — add one mana of any type that land produced",
						ManaTapSubtype: game.ManaTapAnyLand,
						ManaAdds:       game.ManaAddsOneOfTheTypesProduced,
						Repeats:        true,
						Duration:       &d,
					})
					return nil
				}),
		},
	})
}
