package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reap — Instant {1}{G} (Tempest, #5628):
//
//	"Return up to X target cards from your graveyard to your hand, where X
//	 is the number of black permanents target opponent controls as you
//	 cast this spell."
//
// X is defined by the opponent the caster targets, a choice CR 601.2b
// moves to the announcement ("If the value of that variable is defined in
// the text of the spell by a choice that player would make later in the
// announcement or resolution of the spell, that player makes that choice
// at this time instead"), so the opponent is the first clause and the
// cards' ceiling is read off it as the spell is cast
// (UpToXTargetsReadOffAnotherPick, variable_target_counts.go). A black
// permanent that leaves or a colour that changes in response changes
// nothing. Each card still legal as the spell resolves is returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7fcb8472-1e77-4dcd-b18f-8abf8806da08",
		Name:         "Reap",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets: effects.Clauses(
			effects.TargetPlayer("target opponent", effects.Opponent()),
			effects.UpToXTargetsReadOffAnotherPick(
				effects.TargetCardInGraveyard("up to X target cards from your graveyard", effects.YouOwn()), 0, reapBlackPermanents),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ReturnLegalGraveyardTargetsToHand(ctx)
		},
	})
}

// reapBlackPermanents is X: the black permanents the targeted opponent
// controls, read as Reap is cast.
var reapBlackPermanents = game.RegisterPickCount("reap/black-permanents-target-opponent-controls",
	func(g *game.Game, _, opponent uuid.UUID) int {
		return len(effects.PermanentsControlledByMatching(g, opponent, effects.OfColor("B")))
	})
