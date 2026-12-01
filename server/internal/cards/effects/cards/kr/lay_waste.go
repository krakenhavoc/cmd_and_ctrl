package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lay Waste — Sorcery {3}{R} (Urza's Saga, #5624):
//
//	"Destroy target land.
//	 Cycling {2} ({2}, Discard this card: Draw a card.)"
//
// Barbarian Riftcutter's destruction of a land, and the shared cycling row.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "04cc9d99-69a9-499b-91bc-f2f30d217bdd",
		Name:         "Lay Waste",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target land", effects.Land()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyChosenPermanent(ctx.Game, item)
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{2}")},
	})
}
