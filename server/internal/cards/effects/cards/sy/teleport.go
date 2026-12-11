package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Teleport — Instant {U}{U}{U} (Legends, S82 OLD batch 877, #5639):
//
//	"Cast this spell only during the declare attackers step.
//	 Target creature can't be blocked this turn."
//
// The timing is a CastCondition (the declare attackers step, with no "you were
// attacked" rider); the body is Infiltrate's shared can't-be-blocked effect.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9efcf3d1-a0be-4a34-90c6-85a46b48fb83",
		Name:         "Teleport",
		Completeness: effects.CompletenessFull,
		CastCondition: func(g *game.Game, _ uuid.UUID, _ game.Card) bool {
			return g.Turn.Step == game.StepDeclareAttackers
		},
		CastConditionLabel: "Cast this spell only during the declare attackers step.",
		Targets:            effects.TargetCreature("target creature"),
		Purpose:            effects.WithAnswers(effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)), game.AnswerCombatGrant),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.TargetCantBeBlockedThisTurn("Teleport")(ctx.Game, item)
		},
	})
}
