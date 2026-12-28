package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// MoveCounters moves up to n counters of one kind from one permanent onto
// another and reports how many were moved. Moving a counter is removing it
// from the first and putting it on the second, and if either can't be done
// neither is (CR 122.5, game.CanMoveCounterForEffect): the counters stay
// where they are and the report is zero. The placement is an ordinary one, so
// Hardened Scales or Doubling Season changes how many arrive, not how many
// were moved.
func MoveCounters(ctx *Context, from, to uuid.UUID, kind string, n int) (int, error) {
	return moveCountersAs(ctx, from, to, kind, kind, n)
}

// moveCountersAs is MoveCounters for a card that says the moved counter
// becomes a counter of another kind (Giant Fan).
func moveCountersAs(ctx *Context, from, to uuid.UUID, kind, as string, n int) (int, error) {
	if ctx.IsNewSourceObject(to) || !ctx.Game.CanMoveCounterForEffect(from, to, kind, as) {
		return 0, nil
	}
	moved, err := SocB9RemoveCounters(ctx, from, kind, n)
	if err != nil || moved <= 0 {
		return 0, err
	}
	return moved, AddCounter{Target: to, Kind: as, N: moved}.Apply(ctx)
}

// MoveCountersOfEachKind moves counters[kind] counters of each kind, in kind
// order, and reports how many were moved altogether. A kind that can't be
// moved stays while the others go.
func MoveCountersOfEachKind(ctx *Context, from, to uuid.UUID, counters map[string]int) (int, error) {
	total := 0
	for _, kind := range SocB9CounterKinds(game.Card{Counters: counters}) {
		moved, err := MoveCounters(ctx, from, to, kind, counters[kind])
		if err != nil {
			return total, err
		}
		total += moved
	}
	return total, nil
}
