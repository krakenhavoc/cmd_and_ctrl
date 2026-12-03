package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gen, Confider of Ages — Legendary Creature — Human Wizard {W}{U}{B}{R}{G}, 0/0
// (Unknown Event, S82 gap7 f164, #6479):
//
//	"Gen gets +1/+1 for each different year of release among other nontoken
//	 permanents you control. (For example, if a card was released in 1993,
//	 that's one year of release. Specific editions matter.)
//	 Whenever Gen attacks, if its power is 30 or greater, you win the game."
//
// The year is the release date of the printing each permanent's card shows
// (game.PrintedFacts.ReleasedAt, so specific editions matter); a permanent
// with no printing shows none, and tokens are not counted. The attack trigger's
// "if" is an intervening one (CR 603.4): checked as Gen is declared as an
// attacker and again as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "85014e2f-668d-4814-ae9e-be511e036421",
		Name:         "Gen, Confider of Ages",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Gen gets +1/+1 for each different year of release among other nontoken permanents you control.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.DifferentReleaseYearsAmongOtherNontokenPermanents(g, source)
				c.Power += n
				c.Toughness += n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.Cmdr2S33CondThisPowerAtLeast{N: 30},
				effects.On(game.EventAttack, effects.ThisAttacked, "Gen, Confider of Ages — you win the game", effects.Do(effects.WinTheGame{}))),
		},
	})
}
