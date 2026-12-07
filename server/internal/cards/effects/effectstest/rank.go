package effectstest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// GiveRank puts the catalog Rank card `oracle` into p's command zone as
// their rank (S82 seam S7-21, game/rank.go) and returns its instance ID.
func GiveRank(t *testing.T, g *game.Game, p *game.Player, oracle string) uuid.UUID {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("rank %s is not registered", oracle)
	}
	g.GiveRankForTest(p.ID, game.Card{Name: spec.Name, TypeLine: "Rank", OracleID: oracle})
	var id uuid.UUID
	g.WithWriteLock(func() {
		r, ok := g.RankOf(p.ID)
		if !ok {
			t.Fatalf("%s was not given to seat %d", spec.Name, p.Seat)
		}
		id = r.InstanceID
	})
	return id
}
