package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dralnu's Pet — Creature — Shapeshifter {1}{U}{U}, 2/2 (Planeshift,
// #5615):
//
//	"Kicker—{2}{B}, Discard a creature card. (You may pay {2}{B} and
//	 discard a creature card in addition to any other costs as you cast
//	 this spell.)
//	 If this creature was kicked, it enters with flying and with X +1/+1
//	 counters on it, where X is the discarded card's mana value."
//
// The kicker is KickerDiscardACreatureCard (discard_cost_forms.go): the
// caster names a creature card in hand, discarded with the spell on the
// stack (CR 702.33a, 601.2h). The counters are the kicked entry (CR
// 614.1c), X read off the discarded card (game.CastCounts.
// DiscardedManaValue); flying is a layer 6 grant keyed on the permanent's
// own kicker record, as Benalish Lancer's first strike is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "ee626bd3-c18b-4d26-a9bd-8c23bdc02090",
		Name:          "Dralnu's Pet",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.KickerDiscardACreatureCard("{2}{B}")},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{{
			Kind: game.CounterPlusOne,
			Count: func(cast game.CastCounts) int {
				if cast.Kicked == 0 {
					return 0
				}
				return cast.DiscardedManaValue
			},
		}},
		Static: []game.StaticAbility{effects.OldB650KickedKeywordGrant("flying")},
	})
}
