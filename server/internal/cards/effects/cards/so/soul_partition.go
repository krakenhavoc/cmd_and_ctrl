package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Partition — Instant {1}{W} (The Brothers' War):
//
//	"Exile target nonland permanent. For as long as that card remains
//	 exiled, its owner may play it. A spell cast by an opponent this way
//	 costs {2} more to cast."
//
// Zero, Incorporeal Sensate's sentence with the tax only on an OPPONENT's
// cast: the owner of the card is an opponent of Soul Partition's
// controller exactly when the permanent was not theirs, so the {2} rides
// the grant only then (CostMore). A token is exiled and ceases to exist
// (CR 111.7), so it has nothing to play (the grant lands on nothing).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2cfd5c18-47d0-4549-aacc-2428db21df2f",
		Name:         "Soul Partition",
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.ExileWithPermission{Target: id, WhileExiled: true, CostMore: soulPartitionTax(ctx, id)}.Apply(ctx)
		},
	})
}

// soulPartitionTax is the {2} on a spell cast through the grant: only an
// OPPONENT of Soul Partition's controller pays it, and that is the owner of
// the exiled card exactly when it was not the controller's own. A token
// ceases to exist in exile (CR 111.7), so the grant over it never lands.
func soulPartitionTax(ctx *effects.Context, id uuid.UUID) int {
	c, ok := ctx.Game.LookupCardForEffect(id)
	if ok && ctx.Game.IsOpponent(ctx.Controller(), c.Owner) {
		return 2
	}
	return 0
}
