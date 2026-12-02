package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Restless Dreams — Sorcery {B} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard X cards.
//	 Return X target creature cards from your graveyard to your hand."
//
// Firestorm's cost (DiscardXCost: the X announced with the cast is the number
// of cards discarded, CR 601.2f) with X target creature cards in the caster's
// graveyard. The targets are chosen before the cost is paid, so the discarded
// cards are not among them (CR 601.2c, 601.2h). Each target still in the
// graveyard as the spell resolves returns to hand (CR 608.2b).
//
// No simplification.
func init() {
	targets := effects.TargetCardInGraveyard("X target creature cards from your graveyard", effects.Creature(), effects.YouOwn())
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:       "65f1dd09-0640-47f8-8bfd-7aceaa5646a6",
		Name:           "Restless Dreams",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardXCost(),
		Targets:        targets,
		Purpose:        game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ReturnLegalGraveyardTargetsToHand(ctx)
		},
	})
}
