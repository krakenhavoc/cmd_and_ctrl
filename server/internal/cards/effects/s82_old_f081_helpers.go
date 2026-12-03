package effects

import (
	"math"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f081_helpers.go — shared shapes of the gap7 batch f081 cards
// (#6479), in a file of their own so concurrent batches never collide.

// OnLazyCaterersSequence reports whether n is a term of the lazy caterer's
// sequence (OEIS A000124: 1, 2, 4, 7, 11, 16, 22, ...): n = k(k+1)/2 + 1 for
// some k >= 0. Zero and negatives are on it never.
func OnLazyCaterersSequence(n int) bool {
	if n < 1 {
		return false
	}
	// k(k+1)/2 = n-1, so 8(n-1)+1 must be an odd perfect square.
	return IsSquareNumber(8*(n-1) + 1)
}

// IsFibonacciNumber reports whether n is a Fibonacci number (1, 2, 3, 5, 8,
// ...). 5n²+4 or 5n²-4 is a perfect square exactly then. A life total of 0 is
// one too, but a player at 0 has lost, so it never matters to a card.
func IsFibonacciNumber(n int) bool {
	if n < 0 {
		return false
	}
	return IsSquareNumber(5*n*n+4) || IsSquareNumber(5*n*n-4)
}

// IsSquareNumber reports whether n is a perfect square (0, 1, 4, 9, ...).
func IsSquareNumber(n int) bool {
	if n < 0 {
		return false
	}
	r := int(math.Round(math.Sqrt(float64(n))))
	return r*r == n
}

// PutCountersOnEachCreatureYouControlWhere puts n counters of `kind` on each
// creature the resolving ability's controller controls that `keep` accepts,
// as one placement per creature (so a counter replacement applies once to
// the n, CR 614). The set is fixed before any counter is placed (CR 608.2).
func PutCountersOnEachCreatureYouControlWhere(ctx *Context, kind string, n int, keep func(c game.Card) bool) error {
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsCreature() && keep(c) {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
			continue
		}
		if err := (AddCounter{Target: id, Kind: kind, N: n}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// F081LifeTotal is a player's life total, 0 for a player who is gone.
func F081LifeTotal(g *game.Game, player uuid.UUID) int {
	if p := g.PlayerByIDForEffect(player); p != nil {
		return p.Life
	}
	return 0
}
