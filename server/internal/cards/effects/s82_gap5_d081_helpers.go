package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d081_helpers.go — shapes of gap batch d081 (#5595, S82).

// DestroyClauseTargets is "Destroy target A and target B" over the first
// `clauses` target clauses of the resolving spell (Boom): each clause's pick is
// re-judged as the spell resolves (CR 608.2b), and one that is no longer legal
// is skipped while the others are still destroyed.
func DestroyClauseTargets(ctx *Context, clauses int) error {
	var ids []uuid.UUID
	for slot := 0; slot < clauses; slot++ {
		if t, ok := ctx.ClauseTarget(slot); ok && t.Kind == game.TargetCard && ctx.IsTargetLegal(t) {
			ids = append(ids, t.ID)
		}
	}
	ctx.Game.DestroyPermanentsForEffect(ids)
	return nil
}
