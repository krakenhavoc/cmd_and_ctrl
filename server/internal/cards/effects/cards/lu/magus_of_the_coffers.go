package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Coffers — Creature — Human Wizard {4}{B}, 4/4:
//
//	"{2}, {T}: Add {B} for each Swamp you control."
//
// Cabal Coffers on a creature: the same mana ability, the same
// effective-subtype Swamp count (so Urborg, Tomb of Yawgmoth grows
// it), the same {2} mana component. The {T} makes it subject to
// summoning sickness, which the engine applies to a creature's own
// tap-cost abilities. Auto-tappable since #8133, as Cabal Coffers is:
// the costed planner (#2455) funds the {2} and reads the Swamp count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23dd895c-92bd-4af0-8b1a-7d76ca49178f",
		Name:         "Magus of the Coffers",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:           effects.ManaAbilityCost{Tap: true, Mana: "{2}"},
			ProducedAmount: effects.ProducedPerPermanent("B", effects.MatchLandSubtype("Swamp")),
			Label:          "{2}, {T}: Add {B} for each Swamp you control",
		}},
	})
}
