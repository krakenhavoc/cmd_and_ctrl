package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Noxious Bayou — Land (Mystery Booster 2 playtest, #6479):
//
//	"{T}: Add {B} or {G}. You get a poison counter."
//
// Mox Poison's rider on a two-colour land: the poison counter is part of the
// mana ability, so it lands with the mana (CR 605.3b), not as a trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "93dbcf2c-4126-48d1-8eab-f368efcf8e62",
		Name:         "Noxious Bayou",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{B|G}",
			Label:    "{T}: Add {B} or {G}. You get a poison counter.",
			Rider: func(g *game.Game, controller, source uuid.UUID) error {
				return g.AddPlayerCounterByForEffect(controller, controller, game.CounterPoison, 1)
			},
		}},
	})
}
