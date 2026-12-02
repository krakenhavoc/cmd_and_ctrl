package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lantern-Lit Graveyard — Land (Champions of Kamigawa, S82 OLD gap batch d113,
// #5603):
//
//	"{T}: Add {C}.
//	 {T}: Add {B} or {R}. This land doesn't untap during your next untap step."
//
// Two mana abilities. The second's rider is River Delta's shape (part of the
// mana ability, so it does not use the stack, CR 605.3b): the one-shot "doesn't
// untap during your next untap step" mark of ADR 0058, keyed to the controller's
// untap step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "73a39a1b-2fb7-4328-8718-18569ae28e9e",
		Name:         "Lantern-Lit Graveyard",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "{T}: Add {C}.",
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{B|R}",
				Label:    "{T}: Add {B} or {R}. This land doesn't untap during your next untap step.",
				Rider: func(g *game.Game, player uuid.UUID, source uuid.UUID) error {
					return g.SkipNextUntapStepsForEffect(source, player, 1)
				},
			},
		},
	})
}
