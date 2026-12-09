package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Disharmony — Instant {2}{R} (Legends, S82 OLD batch 877, #5639):
//
//	"Cast this spell only during combat before blockers are declared.
//	 Untap target attacking creature and remove it from combat. Gain control of
//	 that creature until end of turn."
//
// The timing is Blaze of Glory's: the beginning of combat or the declare
// attackers step. The creature is untapped, removed from combat (CR 506.4)
// and then stolen until end of turn, in the printed order.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc4f1aa1-e252-4454-9ad9-d41682dff13b",
		Name:         "Disharmony",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		CastCondition: func(g *game.Game, _ uuid.UUID, _ game.Card) bool {
			return g.Turn.Step == game.StepBeginCombat || g.Turn.Step == game.StepDeclareAttackers
		},
		CastConditionLabel: "Cast this spell only during combat before blockers are declared.",
		Targets:            effects.TargetCreature("target attacking creature", effects.AttackingCreature()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ts := ctx.LegalTargets()
			if len(ts) == 0 || ts[0].Kind != game.TargetCard {
				return nil
			}
			id := ts[0].ID
			if err := (effects.UntapTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
			if err := ctx.Game.RemoveFromCombatForEffect(id); err != nil {
				return err
			}
			return effects.GainControl{
				Target:   id,
				Duration: effects.DurationUntilEndOfTurn(ctx),
				Label:    "Disharmony — gain control until end of turn",
			}.Apply(ctx)
		},
	})
}
