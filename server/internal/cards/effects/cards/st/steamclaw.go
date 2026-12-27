package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Steamclaw — Artifact {2} (Odyssey, #5613):
//
//	"{3}, {T}: Exile target card from a graveyard.
//	 {1}, Sacrifice this artifact: Exile target card from a graveyard."
//
// Moratorium Stone's first ability, twice: a tapping one at {3} and a
// sacrificing one at {1}. The Steamclaw is gone as the second resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8cbc0fa4-4f62-47e1-90dc-c21d2682a493",
		Name:         "Steamclaw",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}, {T}: Exile target card from a graveyard.",
				Purpose: effects.WithAnswers(effects.ForTargets(effects.ExilesFromGraveyard(0, "")), game.AnswerGraveyard),
				Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				Targets: effects.TargetCardInGraveyard("target card from a graveyard"),
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.ExileTargetCards(ctx.Game, ctx.Item)
				})),
			},
			{
				Label:   "{1}, Sacrifice this artifact: Exile target card from a graveyard.",
				Purpose: effects.WithAnswers(effects.ForTargets(effects.ExilesFromGraveyard(0, "")), game.AnswerGraveyard),
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeThis()),
				Targets: effects.TargetCardInGraveyard("target card from a graveyard"),
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.ExileTargetCards(ctx.Game, ctx.Item)
				})),
			},
		},
	})
}
