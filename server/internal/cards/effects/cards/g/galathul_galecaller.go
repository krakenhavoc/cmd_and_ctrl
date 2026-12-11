package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Galathul Galecaller // Corvid Squall — Creature — Bird Wizard {1}{U}, 2/1
// // Sorcery {1}{U} (Alchemy, prepare):
//
//	"Flash
//	 Flying
//	 Whenever this creature attacks, it becomes prepared.
//	 //
//	 Conjure a card named Storm Crow onto the battlefield.
//	 Storm"
//
// Becoming prepared is Abigale's BecomePrepared; the prepare spell is the
// second face under the oracle id plus "#1", with Storm's cast trigger
// (CR 702.40), each copy conjuring its own Storm Crow. Storm Crow is a real
// conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	const oracle = "903bb1dc-09cc-4dc2-8400-5a36ce9c8d6e"
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Galathul Galecaller",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Galathul Galecaller — it becomes prepared",
				func(g *game.Game, item *game.StackItem) error {
					return effects.BecomePrepared{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Corvid Squall",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Storm()},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CheckConjure("Corvid Squall", effects.Conjure{
				Names: []string{"Storm Crow"}, Zone: game.ZoneBattlefield,
			}).Apply(ctx)
		},
	})
}
