package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Are Unworthy of Mercy — Scheme (Duskmourn Commander, GAP7 batch f217,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent sacrifices a nonland
//	 permanent of their choice. If you control six or more lands, each
//	 opponent sacrifices three nonland permanents of their choice instead."
//
// The land count is read as the ability resolves (CR 608.2c). Each opponent,
// in APNAP order, chooses their own permanents (not targeted) and all the
// choices are sacrificed together; a player with fewer sacrifices what they
// have.
//
// No simplification.
func init() {
	const name = "You Are Unworthy of Mercy"
	effects.Register(effects.Spec{
		OracleID:     "651cd400-e831-4cc1-926d-1e38c81649ce",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictOpponents, effects.WhenYouSetThisSchemeInMotion(name+" — each opponent sacrifices a nonland permanent (three if you control six or more lands)",
				func(g *game.Game, item *game.StackItem) error {
					if effects.F217ControlsSixOrMoreLands(g, item.Controller) {
						return effects.EachOpponentSacrificesNNonlandPermanents(3, name+" — choose three nonland permanents to sacrifice")(g, item)
					}
					return effects.EachOpponentSacrificesNNonlandPermanents(1, name+" — choose a nonland permanent to sacrifice")(g, item)
				})),
		},
	})
}
