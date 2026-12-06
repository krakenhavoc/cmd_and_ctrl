package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nothing Can Stop Me Now — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7
// batch f221, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 If a source an opponent controls would deal damage to you, prevent 1 of
//	 that damage.
//	 At the beginning of each end step, if you've been dealt 5 or more damage
//	 this turn, abandon this scheme."
//
// The first line is Valkmira's prevention (CR 615.1a) over the archenemy
// alone, working from the face-up scheme in the command zone (CR 314.4). The
// trigger is every player's end step with an intervening "if" (CR 603.4) on
// the damage dealt to you this turn, combat and noncombat together (Boarded
// Window's reading), checked as the end step begins and again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d239f58-d71d-4fdc-823d-d61bb7762389",
		Name:         "Nothing Can Stop Me Now",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.F221PreventOneDamageToYou("Nothing Can Stop Me Now")},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(nothingCanStopMeNowDealtFive,
				effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return ev.Kind == game.EventBeginEndStep && g.DamageTakenThisTurn(source.Controller) >= 5
				}, "Nothing Can Stop Me Now — abandon this scheme", func(g *game.Game, item *game.StackItem) error {
					effects.AbandonThisScheme(g, item)
					return nil
				})),
		},
	})
}

var nothingCanStopMeNowDealtFive = effects.CondBoard{
	Name: "you were dealt 5 or more damage this turn",
	Test: func(ctx *effects.Context) bool { return ctx.Game.DamageTakenThisTurn(ctx.Controller()) >= 5 },
}
