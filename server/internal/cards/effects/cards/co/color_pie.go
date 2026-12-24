package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Color Pie — Artifact — Food {1} (Unknown Event, S82 gap7 f054, #6479):
//
//	"{2}, {T}, Sacrifice this artifact: You gain 3 life. Draw a card. Exile
//	 up to one target card from a graveyard. This artifact deals 1 damage to
//	 each opponent. Target player adds one mana of any color."
//
// Two target clauses, announced with the activation: up to one card in any
// graveyard, and a player. The sentences resolve in printed order; a target
// that has become illegal is skipped (CR 608.2b), and the rest still happen.
// The artifact deals its damage as it last existed (CR 608.2h). The mana goes
// into the target player's pool, and that player picks its color.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "11b9e781-4ca5-4a27-b179-eb18344b65bd",
		Name:         "Color Pie",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Sacrifice this artifact: You gain 3 life. Draw a card. Exile up to one target card from a graveyard. This artifact deals 1 damage to each opponent. Target player adds one mana of any color.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue, DamagesUntargetedPlayer: true},
			Cost:    game.AbilityCost{Mana: "{2}", Tap: true, SacrificeSelf: true},
			Targets: effects.Clauses(
				effects.TargetCardInGraveyard("up to one target card from a graveyard").WithCount(0, 1),
				effects.TargetPlayer("target player"),
			),
			Effect: effects.Do(
				effects.GainLife{Amount: 3},
				effects.DrawCards{N: 1},
				effects.Instruction(func(ctx *effects.Context) error {
					for _, t := range ctx.ClauseTargets(0) {
						if t.Kind == game.TargetCard && ctx.IsTargetLegal(t) {
							return effects.ExileTarget{Target: t.ID}.Apply(ctx)
						}
					}
					return nil
				}),
				effects.DamageEachOpponent{N: 1},
				effects.Instruction(func(ctx *effects.Context) error {
					t, ok := ctx.ClauseTarget(1)
					if !ok || t.Kind != game.TargetPlayer || !ctx.IsTargetLegal(t) {
						return nil
					}
					return effects.AddMana{Player: t.ID, Produced: effects.OneColorOfAmount(1)}.Apply(ctx)
				}),
			),
		}},
	})
}
