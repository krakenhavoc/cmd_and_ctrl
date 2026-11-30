package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fossil Find — Sorcery {R/G} (Shadowmoor, #5591):
//
//	"Return a card at random from your graveyard to your hand, then
//	 reorder your graveyard as you choose."
//
// The card is chosen at random from the persisted pick stream (#744) and
// returned to its owner's hand; once that has settled, the caster orders
// what is left of their graveyard (CR 404.2: only an effect lets a player
// change a graveyard's order) through the graveyard_order prompt. A
// graveyard of fewer than two cards has one order and asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97b97728-bfe6-483a-a323-c758f41ff9dc",
		Name:         "Fossil Find",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.S82SeamReturnAtRandomThenReorder("Fossil Find — reorder your graveyard as you choose")(ctx.Game, item)
		},
	})
}
