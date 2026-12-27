package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Bask in Your Silent Awe — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7
// batch f219, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Each opponent can't cast more than one spell each turn.
//	 At the beginning of your upkeep, if no opponent cast a spell since your last
//	 turn ended, abandon this scheme."
//
// The restriction is Rule of Law's cast tally read for the archenemy's
// opponents only (the archenemy may cast as many spells as they like), from the
// face-up scheme as an emblem's restriction is (CR 114.4, 314.4). The upkeep
// ability is an intervening "if" (CR 603.4), asked as the upkeep begins and
// again as it resolves, and read off the game's event log: casts by other
// players during the turns since the archenemy's previous turn began, those
// during that turn itself excluded (Game.OpponentCastSinceYourLastTurnEndedForEffect).
//
// No simplification.
func init() {
	const name = "I Bask in Your Silent Awe"
	noneCast := func(g *game.Game, you game.Card) bool {
		return !g.OpponentCastSinceYourLastTurnEndedForEffect(you.Controller)
	}
	effects.Register(effects.Spec{
		OracleID:     "bf77c996-df58-45d8-bce7-6de3e4fa20da",
		Name:         name,
		Completeness: effects.CompletenessFull,
		CastRestrictions: []game.CastRestriction{{
			Label: name + " — each opponent can't cast more than one spell each turn",
			Forbids: func(q game.CastQuery) bool {
				return q.Game.IsOpponent(q.Source.Controller, q.Controller) && q.Game.CastTallyFor(q.Controller).Total >= 1
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(
				effects.CondBoard{Name: "no opponent cast a spell since your last turn ended", Test: func(ctx *effects.Context) bool {
					return !ctx.Game.OpponentCastSinceYourLastTurnEndedForEffect(ctx.Controller())
				}},
				effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return ev.Actor == source.Controller && noneCast(g, *source)
				}, name+" — abandon this scheme",
					func(g *game.Game, item *game.StackItem) error {
						effects.AbandonThisScheme(g, item)
						return nil
					})),
		},
	})
}
