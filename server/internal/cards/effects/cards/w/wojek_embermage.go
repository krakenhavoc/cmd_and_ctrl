package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wojek Embermage — Creature — Human Wizard {3}{R}, 1/2:
//
//	"Radiance — {T}: This creature deals 1 damage to target creature and
//	 each other creature that shares a color with it."
//
// The creatures are read as the ability resolves (radianceSet, #5736),
// whoever controls them, the Embermage itself included when it shares a
// colour with the target, and each is dealt 1 damage by the Embermage as
// one instruction (radianceDamage). A {T} ability, so it waits out
// summoning sickness (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ac8630ac-defb-4774-ac71-d35fe02a7324",
		Name:         "Wojek Embermage",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals 1 damage to target creature and each other creature that shares a color with it.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.HittingUntargetedPermanents(effects.ForTargets(effects.DamageToTarget(0, 1))),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RadianceDamage(effects.NewContext(g, item), 1, game.KeyedTail{})
			},
		}},
	})
}
