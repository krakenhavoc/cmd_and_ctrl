package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mana Echoes — Enchantment {2}{R}{R} (Onslaught, S82 gap batch d047, #5610):
//
//	"Whenever a creature enters, you may add an amount of {C} equal to the number of
//	 creatures you control that share a creature type with it."
//
// A trigger on any creature entering, whoever controls it. The "may" is asked as it
// resolves (CR 603.5); accepting adds the colorless mana as the ability resolves, not as
// a mana ability, so it uses the stack and empties with the step (CR 106.4). The count
// is read as it resolves through the layered view: your creatures that share a creature
// type with the one that entered (itself included, if it is yours), a changeling
// sharing with every creature that has a type (CR 702.73a); the entered creature is read
// as it last existed if it has left.
//
// No simplification.
func init() {
	const name = "Mana Echoes"
	effects.Register(effects.Spec{
		OracleID:     "369e90e5-a31b-49cc-b594-8a853f244be1",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, effects.AnyCreatureEntered, name+" — you may add {C} for each creature you control that shares a creature type with it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.AddMana{Amount: effects.ManaN(effects.ManaEchoesAmount(ctx), "C")}.Apply(ctx)
				}),
				name+" — add {C}?"),
		},
	})
}
