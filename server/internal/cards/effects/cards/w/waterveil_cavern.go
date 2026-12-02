package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Waterveil Cavern — Land (Champions of Kamigawa, S82 OLD gap batch d121,
// #5603):
//
//	"{T}: Add {C}.
//	 {T}: Add {U} or {B}. This land doesn't untap during your next untap step."
//
// Two mana abilities. The second one's freeze is part of it, so it does not use
// the stack (CR 605.3b): a rider on the ability records that this object sits out
// its controller's next untap step (Game.SkipNextUntapStepsForEffect), whichever
// of the two colours was taken. The {C} ability has no such clause.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3debfa0d-9945-4a85-a714-7c3d3d74de4e",
		Name:         "Waterveil Cavern",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			effects.PainlessColorless(),
			{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{U|B}",
				Label:    "{T}: Add {U} or {B}. This land doesn't untap during your next untap step.",
				Rider: func(g *game.Game, controller, source uuid.UUID) error {
					return g.SkipNextUntapStepsForEffect(source, controller, 1)
				},
			},
		},
	})
}
