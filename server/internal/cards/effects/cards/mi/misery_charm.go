package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Misery Charm — Instant {B} (Onslaught, S82 gap batch d047, #5610):
//
//	"Choose one —
//	 • Destroy target Cleric.
//	 • Return target Cleric card from your graveyard to your hand.
//	 • Target player loses 2 life."
//
// Betrayal of Flesh's modal shape: each bullet reads its own target as it resolves
// and does nothing if it is gone (CR 608.2b). A Cleric is any permanent with the Cleric
// type, read through the layered view; the returned card is one of your own in your
// graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "46aa8dca-2a7d-4bff-9323-5f6933ca95f2",
		Name:         "Misery Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Destroy target Cleric.", effects.TargetCreature("target Cleric", effects.HasSubtype("Cleric")), effects.DestroyTheModesTarget),
				game.Purpose{Answers: game.AnswerRemove}),
			effects.ModeDoing("Return target Cleric card from your graveyard to your hand.",
				effects.TargetCardInGraveyard("target Cleric card from your graveyard", effects.YouOwn(), effects.HasSubtype("Cleric")),
				effects.RfCreatureBModeTargetDoes(func(ctx *effects.Context, id uuid.UUID) error {
					return effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}.Apply(ctx)
				})),
			effects.ModeWithPurpose(effects.ModeSteps("Target player loses 2 life.", effects.TargetPlayer("target player"), effects.ModeTargetPlayerLosesLife(2)), effects.ForTargets(game.TargetPurpose{Slot: 0, LifeLoss: 2})),
		),
	})
}
