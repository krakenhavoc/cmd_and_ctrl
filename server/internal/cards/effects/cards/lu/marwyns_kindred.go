package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marwyn's Kindred — Sorcery {X}{2}{G}{G} (Year of the Dominaria United, Arena
// Alchemy; #6479):
//
//	"Conjure a card named Marwyn, the Nurturer and X cards named Llanowar Elves
//	 onto the battlefield."
//
// One conjure of 1 + X names, entering together (CR 603.6a): the Elves see
// Marwyn enter and the other way round, so Marwyn grows for each. X is the
// announced value, read as the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dbb75957-0d17-4c35-a979-b1b63f287a55",
		Name:         "Marwyn's Kindred",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			names := []string{"Marwyn, the Nurturer"}
			for i := 0; i < item.XValue; i++ {
				names = append(names, "Llanowar Elves")
			}
			return effects.CheckConjure("Marwyn's Kindred", effects.Conjure{Names: names, Zone: game.ZoneBattlefield}).Apply(ctx)
		},
	})
}
