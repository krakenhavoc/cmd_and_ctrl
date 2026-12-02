package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tears of Rage — Instant {2}{R}{R} (Darksteel, S82 OLD gap batch d068, #5605):
//
//	"Cast this spell only during the declare attackers step.
//	 Attacking creatures you control get +X/+0 until end of turn, where X is the
//	 number of attacking creatures. Sacrifice those creatures at the beginning of
//	 the next end step."
//
// Teleport's timing (the declare attackers step, with no "you were attacked" rider)
// and Wake the Dead's per-creature delayed sacrifice (OldD068TearsOfRage). X counts
// every attacking creature on the table, the bonus and the sacrifice go to the
// caster's own attackers as they stand when the spell resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "564ffd21-bffb-488d-a496-cca29f344cdc",
		Name:         "Tears of Rage",
		Completeness: effects.CompletenessFull,
		CastCondition: func(g *game.Game, _ uuid.UUID, _ game.Card) bool {
			return g.Turn.Step == game.StepDeclareAttackers
		},
		CastConditionLabel: "Cast this spell only during the declare attackers step.",
		Purpose:            game.Purpose{Answers: game.AnswerCombatGrant},
		OnResolve:          effects.OldD068TearsOfRage,
	})
}
