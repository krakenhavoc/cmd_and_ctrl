package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pinecrest Ridge — Land (Champions of Kamigawa, S82 OLD gap batch d116, #5603):
//
//	"{T}: Add {C}.
//	 {T}: Add {R} or {G}. This land doesn't untap during your next untap step."
//
// Two mana abilities. The second's rider is River Delta's shape (part of the mana
// ability, so it does not use the stack, CR 605.3b): the one-shot "doesn't untap
// during your next untap step" mark of ADR 0058, keyed to the controller's untap
// step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d8ef7c7b-0201-4978-ac73-fd376a19830f",
		Name:         "Pinecrest Ridge",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{C}",
				Label:    "{T}: Add {C}.",
			},
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{R|G}",
				Label:    "{T}: Add {R} or {G}. This land doesn't untap during your next untap step.",
				Rider: func(g *game.Game, player uuid.UUID, source uuid.UUID) error {
					return g.SkipNextUntapStepsForEffect(source, player, 1)
				},
			},
		},
	})
}
