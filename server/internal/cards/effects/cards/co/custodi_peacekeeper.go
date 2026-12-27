package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Custodi Peacekeeper — Creature — Human Cleric {2}{W}, 2/3 (Conspiracy:
// Take the Crown, #5540):
//
//	"Reveal this card as you draft it and note how many cards you've
//	 drafted this draft round, including this card.
//	 {W}, {T}: Tap target creature with power less than or equal to the
//	 highest number you noted for cards named Custodi Peacekeeper."
//
// The draft notes the count (internal/draft, #6102, CR 905.2b). The
// target restriction reads the activator's highest note as the target is
// chosen and again on resolution (CR 608.2b), as Vedalken Shackles reads
// its Islands. Outside a draft nothing was noted and the bound is 0, so
// only a creature with power 0 or less can be tapped (#5724's blank
// value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "abd78909-72dc-4d36-8990-39995fd071da",
		Name:         "Custodi Peacekeeper",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}: Tap target creature with power less than or equal to the highest number you noted for cards named Custodi Peacekeeper.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.Plus(effects.ManaCost("{W}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature with power less than or equal to the highest number you noted for cards named Custodi Peacekeeper", effects.PowerAtMostDraftNoted("Custodi Peacekeeper")),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
