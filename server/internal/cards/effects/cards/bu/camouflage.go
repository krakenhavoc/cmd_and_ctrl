package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Camouflage — Instant {G} (Limited Edition Alpha, S82 OLD b898, #5642):
//
//	"Cast this spell only during your declare attackers step.
//	 This turn, instead of declaring blockers, each defending player chooses
//	 any number of creatures they control and divides them into a number of
//	 piles equal to the number of attacking creatures for whom that player is
//	 the defending player. Creatures those players control that can block
//	 additional creatures may likewise be put into additional piles. Assign
//	 each pile to a different one of those attacking creatures at random. Each
//	 creature in a pile that can block the creature that pile is assigned to
//	 does so. (Piles can be empty.)"
//
// BlocksByPilesThisTurn (#6200, CR 700.3); the cast restriction is the card's
// own, read against the active player so it is only castable on your own
// declare attackers step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9cf44db4-627a-4197-9588-6da72e41f03d",
		Name:         "Camouflage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerCombatGrant},
		CastCondition: func(g *game.Game, you uuid.UUID, _ game.Card) bool {
			return g.Turn.Step == game.StepDeclareAttackers && g.Seats[g.Turn.ActiveSeat].ID == you
		},
		CastConditionLabel: "Cast this spell only during your declare attackers step.",
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.BlocksByPilesThisTurn("Camouflage")(ctx.Game, item)
		},
	})
}
