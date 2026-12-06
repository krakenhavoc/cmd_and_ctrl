package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// All in Good Time — Scheme (Archenemy: Nicol Bolas, GAP7 batch f218, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, take an extra turn after this one.
//	 Schemes can't be set in motion that turn."
//
// The extra turn is TakeExtraTurn (CR 500.7); "schemes can't be set in motion
// that turn" is a game-wide rules gate (game.ModSchemesCantBeSetInMotion) queued
// with that turn and registered as it begins, ended at its cleanup step, so it
// covers none of the turn the scheme was set in motion in. The set-in-motion
// turn-based action (CR 904.9) and any effect that says to set a scheme in
// motion both refuse while it holds.
//
// No simplification.
func init() {
	const name = "All in Good Time"
	effects.Register(effects.Spec{
		OracleID:     "402ba90d-6c41-49ee-ab50-7f0a466f66fe",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{ExtraTurns: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — take an extra turn after this one; schemes can't be set in motion that turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.TakeExtraTurn{
						DuringThatTurn: []game.Mod{{Kind: game.ModSchemesCantBeSetInMotion}},
						Label:          name + " — schemes can't be set in motion that turn",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
