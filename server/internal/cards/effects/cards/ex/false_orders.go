package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// False Orders — Instant {R} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Cast this spell only during the declare blockers step.
//	 Remove target creature defending player controls from combat. Creatures
//	 it was blocking that had become blocked by only that creature this combat
//	 become unblocked. You may have it block an attacking creature of your
//	 choice."
//
// Balduvian Warlord's removal and unblocking (RemoveBlockerUnblockingForEffect),
// cast during the declare blockers step at a creature a defending player
// controls, with an optional re-block of an attacker it could block.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38c5c952-8153-4d98-89b5-a75260383345",
		Name:         "False Orders",
		Completeness: effects.CompletenessFull,
		CastCondition: func(g *game.Game, _ uuid.UUID, _ game.Card) bool {
			return g.Turn.Step == game.StepDeclareBlockers
		},
		CastConditionLabel: "Cast this spell only during the declare blockers step.",
		Targets:            effects.TargetCreature("target creature defending player controls", effects.ControlledByDefendingPlayer()),
		Purpose:            game.Purpose{Answers: game.AnswerRestrict},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.FalseOrdersResolve(ctx.Game, item)
		},
	})
}
