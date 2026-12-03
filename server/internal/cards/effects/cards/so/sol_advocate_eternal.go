package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sol, Advocate Eternal — Legendary Creature — Dragon Angel {G}{W}{U}{B},
// 4/4 (Mystery Booster playtest 2018, S82 GAP7 batch f237, seam S7-22,
// #6479):
//
//	"Legendary partner (You can have two commanders if this is one of them.
//	 The other one is promoted to legendary.)
//	 Flying, vigilance
//	 Teamwork — Whenever you attack or block with both Sol, Advocate
//	 Eternal and its partner, support 4 and investigate four times."
//
// Legendary partner is a deck-construction rule (CR 903.3a): the deck
// checker pairs Sol with any creature card (deck/commander_variants.go),
// and as the game begins the other commander becomes legendary for the rest
// of the game, in every zone (Spec.PromotesCommanderPartner, S7-22).
//
// "Its partner" is the other commander of Sol's owner; Sol in the
// ninety-nine has none. Teamwork triggers once for an attack declaration
// in which both are attacking, and once for a block declaration in which
// both are blocking (one OncePerBatch trigger watching both kinds). Support
// 4 is a permanent's support (CR 701.41a): up to four OTHER target
// creatures, each getting a +1/+1 counter as it resolves (Sol's partner may
// be one); then four Clues.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                 "3191ef26-eeeb-419b-acbd-f4b496eea0db",
		Name:                     "Sol, Advocate Eternal",
		Completeness:             effects.CompletenessFull,
		PrintedKeywords:          []string{"flying", "vigilance"},
		PromotesCommanderPartner: true,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.Targeting(
				effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.AttackOrBlockWithBothThisAndItsPartner,
					"Sol, Advocate Eternal — teamwork: support 4 and investigate four times",
					func(g *game.Game, item *game.StackItem) error {
						if err := effects.SupportEffect(g, item); err != nil {
							return err
						}
						return effects.Investigate{N: 4}.Apply(effects.NewContext(g, item))
					}),
				effects.SupportTargets(4, true))),
		},
	})
}
