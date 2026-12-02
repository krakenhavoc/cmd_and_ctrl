package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kiku, Night's Flower — Legendary Creature — Human Assassin {B}{B}, 1/1
// (Champions of Kamigawa, #5603):
//
//	"{2}{B}{B}, {T}: Target creature deals damage to itself equal to its
//	 power."
//
// Kiku's Shadow's body (B583TargetCreatureDamagesItself) on a {T} ability:
// the creature is its own damage source, so lifelink, deathtouch and
// protection read it, and its power is read as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "98d68954-bffe-460e-ab83-6a4bbb59cc13",
		Name:         "Kiku, Night's Flower",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}{B}, {T}: Target creature deals damage to itself equal to its power.",
			Cost:    effects.Plus(effects.ManaCost("{2}{B}{B}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B583TargetCreatureDamagesItself(item, effects.NewContext(g, item))
			},
		}},
	})
}
