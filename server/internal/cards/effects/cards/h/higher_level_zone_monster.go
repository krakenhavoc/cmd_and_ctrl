package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Higher Level Zone Monster — Creature — Shapeshifter {3}{U}, 0/0 (Unknown
// Event, S82 GAP9 h018, S9-10, #6479):
//
//	"You may have this creature enter as a copy of any creature on the
//	 battlefield, except it enters with an additional +1/+1 counter on it
//	 and it's the colors of your choice in addition to its other colors."
//
// Clone's copy effect (CR 707.2) with Spark Double's additional counter
// and a colour exception (CR 707.9b): once the creature to copy is picked,
// its controller names one or more colours over the same paused entry
// (game.CopySelector.AddChosenColors), and they join the copied colours in
// the copiable values before it enters, so a copy of it has them too.
//
// No simplification.
func init() {
	r := effects.EntersAsCopyOf(
		"Higher Level Zone Monster",
		effects.AnyCreatureOnBattlefield,
		func(ev *game.ReplacementEvent, _ *game.PrintedValues, _ *game.Game, _ *game.Card) {
			ev.AddCounterAtETB(game.CounterPlusOne, 1)
		},
	)
	r.CopySelector.AddChosenColors = true
	effects.Register(effects.Spec{
		OracleID:     "4761bc3e-ded5-45c9-be05-8a143c30eb39",
		Name:         "Higher Level Zone Monster",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{r},
	})
}
