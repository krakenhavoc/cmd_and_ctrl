package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// next_destroy_removes_damage.go — the card side of
// game.ModNextDestroyRemovesDamage (S82 second pass, #5641).

// NextDestroyRemovesDamageOnTheTarget is "The next time target <permanent>
// would be destroyed this turn, remove all damage marked on it instead"
// (Pyramids) as a whole body: a destruction-replacement record pinned to the
// target until cleanup and spent by its next destruction (CR 614.1a, 120.6).
// It is not a regeneration (CR 614.8): the permanent is not tapped or removed
// from combat, and "can't be regenerated" does not stop it. A target gone or
// illegal by resolution gets nothing (CR 608.2b).
func NextDestroyRemovesDamageOnTheTarget(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		ts := ctx.LegalTargets()
		if len(ts) == 0 || ts[0].Kind != game.TargetCard {
			return nil
		}
		g.NextDestroyRemovesDamageThisTurnForEffect(ctx.Source(), ts[0].ID,
			name+": the next time it would be destroyed this turn, remove all damage from it instead")
		return nil
	}
}
