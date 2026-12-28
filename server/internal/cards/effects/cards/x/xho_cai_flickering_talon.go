package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Xho Cai, Flickering Talon — Legendary Creature — Bird Monk {U}{R}{W}, 2/4
// (Alchemy: Tarkir, S82 GAP7 f100, #6479):
//
//	"Flying, vigilance, haste
//	 When Xho Cai enters, the next noncreature spell you cast costs {1} less to
//	 cast.
//	 Flurry — Whenever you cast your second spell each turn, exile up to one
//	 target creature you control, then return it to the battlefield under its
//	 owner's control."
//
// The enters trigger leaves a one-use promise (game.NextSpellPromise, #1852)
// of {1} off the next noncreature spell, with no stated end, spent by that
// cast. Flurry is one trigger on your second spell cast each turn (the turn's
// cast order, CR 702.40a): up to one target creature you control is exiled and
// then returned at once, under its owner's control, as a new object (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0988d2cd-4e1d-47c6-b0db-0ff0335b12e6",
		Name:            "Xho Cai, Flickering Talon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Xho Cai, Flickering Talon — the next noncreature spell you cast costs {1} less to cast",
				func(g *game.Game, item *game.StackItem) error {
					return effects.GrantNextSpellPromise{From: "Xho Cai, Flickering Talon", NoExpiry: true,
						Promise: game.NextSpellPromise{
							Filter: game.PermissionFilter{NoncreatureOnly: true},
							Reduce: 1,
							Text:   "The next noncreature spell you cast costs {1} less to cast.",
						}}.Apply(effects.NewContext(g, item))
				}),
			effects.Targeting(
				effects.FlickersItsTarget(effects.On(game.EventCast, effects.YouCastYourSecondSpellEachTurn,
					"Xho Cai, Flickering Talon — flurry: exile up to one target creature you control, then return it to the battlefield under its owner's control",
					effects.FlickerFirstLegalTargetUnderOwner)),
				effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1)),
		},
	})
}
