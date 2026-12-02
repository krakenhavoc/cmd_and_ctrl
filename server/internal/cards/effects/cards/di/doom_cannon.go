package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Doom Cannon — Artifact {6} (Onslaught):
//
//	"As this artifact enters, choose a creature type.
//	 {3}, {T}, Sacrifice a creature of the chosen type: This artifact deals
//	 3 damage to any target."
//
// Etchings of the Chosen's sacrifice clause (OfTheChosenType) with a
// damage body; the type is read live from the Cannon.
//
// No simplification.
func init() {
	sacrifice := effects.SacrificeACreature()
	effects.OfTheChosenType(sacrifice.SacrificeOther)
	effects.Register(effects.Spec{
		OracleID:     "c761af28-d7d8-46d3-9bc7-1e44fdf6d0a0",
		Name:         "Doom Cannon",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCreatureTypeAsEnters("Doom Cannon"),
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}, Sacrifice a creature of the chosen type: This artifact deals 3 damage to any target.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet, Targets: effects.ForTargets(effects.DamageToTarget(0, 3)).Targets},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost(), sacrifice),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DamageToFirstTargetStep(3)(item, effects.NewContext(g, item))
			},
		}},
	})
}
