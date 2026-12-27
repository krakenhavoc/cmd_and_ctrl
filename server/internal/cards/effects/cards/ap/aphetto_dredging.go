package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aphetto Dredging — Sorcery {3}{B} (Onslaught, #5610):
//
//	"Return up to three target creature cards of the creature type of your
//	 choice from your graveyard to your hand."
//
// Selective Snare's seam (#6245): the caster names the creature type as the
// spell is cast (CR 601.2c) and every target must be a creature card of that
// type in their graveyard, at announce and again as it resolves (CR 608.2b).
// Zero targets is legal; each target still legal returns to the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                  "6cb8c627-6b2f-48a7-b2d9-8772defea560",
		Name:                      "Aphetto Dredging",
		Completeness:              effects.CompletenessFull,
		Purpose:                   game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerValue},
		ChoosesCreatureTypeAsCast: true,
		Targets: effects.OfTheChosenType(effects.TargetCardInGraveyard("up to three target creature cards of the creature type of your choice from your graveyard",
			effects.YouOwn(), effects.Creature()).WithCount(0, 3)),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ReturnLegalGraveyardTargetsToHand(ctx)
		},
	})
}
