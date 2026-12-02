package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Herd Gnarr — Creature — Beast {3}{G}, 2/2 (Time Spiral, S82 OLD gap batch
// d096, #5596):
//
//	"Whenever another creature you control enters, this creature gets +2/+2
//	 until end of turn."
//
// Crossroads Watcher's enters trigger with a +2/+2 pump on the Gnarr itself,
// lasting until the cleanup step (CR 514.2). It does not trigger on the Gnarr's
// own arrival.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89cf4d99-64e9-4e5c-9edc-ea077a193332",
		Name:         "Herd Gnarr",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverAnotherCreatureEntersUnderYourControl("Herd Gnarr — +2/+2 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.BoostUntilEOT{Target: ctx.Source(), Power: 2, Toughness: 2, Label: "Herd Gnarr — +2/+2"}.Apply(ctx)
				}),
		},
	})
}
