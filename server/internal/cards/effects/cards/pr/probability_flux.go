package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Probability Flux — Phenomenon (Unknown Event playtest, GAP7 seam S7-01,
// #6479):
//
//	"When you encounter this phenomenon, until your next turn, if a player
//	 would roll one or more dice, instead they roll that many dice plus
//	 one and ignore one of the results. (Then planeswalk away from this
//	 phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). The encounter ability leaves a
// stored replacement (game.ModEachRollExtraDieIgnoreOne) that outlives the
// phenomenon: until the planar controller's next turn every roll of one or
// more dice, by any player and of any die (the planar die included), is
// one die more, and the player who rolled chooses one result to ignore
// (the question Ichor Elixir's replacement asks). It applies once to each
// roll (CR 614.5).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b3a7f6b9-1a07-4da8-a90c-6f53a1c4eb28",
		Name:         "Probability Flux",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Probability Flux — until your next turn, every roll is one die more and one result ignored",
				func(g *game.Game, item *game.StackItem) error {
					g.EachRollOneMoreDieUntilYourNextTurnForEffect(item.SourceCardID, item.Controller, "Probability Flux")
					return nil
				}),
		},
	})
}
