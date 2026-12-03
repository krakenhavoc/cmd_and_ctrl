package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crescendo Conductor // Boltwave — Creature — Orc Sorcerer {1}{R}, 2/2 //
// Sorcery {R} (Alchemy, prepare):
//
//	"Reach
//	 Whenever you conjure one or more cards, this creature becomes prepared.
//	 //
//	 Boltwave deals 3 damage to each opponent."
//
// One batch of conjures is one trigger (CR 603.2c): a two-card conjure
// prepares it once. Becoming prepared is Abigale's BecomePrepared, and the
// prepare spell is the second face, registered under the card's oracle id
// plus "#1".
//
// No simplification.
func init() {
	const oracle = "5c478d7d-87ce-4601-bb7e-963f70d74fa0"
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Crescendo Conductor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventConjured,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && ev.Actor == source.Controller
				},
				"Crescendo Conductor — this creature becomes prepared",
				func(g *game.Game, item *game.StackItem) error {
					return effects.BecomePrepared{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				})),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Boltwave",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.DamageToEachOpponent(ctx.Game, item, 3)
		},
	})
}
