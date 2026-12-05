package effectstest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// GiveVanguard puts the catalog vanguard `oracle` into p's command zone
// as their vanguard (S82 seam S7-20, ADR 0232) and returns its instance
// ID. The modifiers are the printed ones the importer would stamp.
func GiveVanguard(t *testing.T, g *game.Game, p *game.Player, oracle string, hand, life int) uuid.UUID {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("vanguard %s is not registered", oracle)
	}
	g.GiveVanguardForTest(p.ID, game.Card{
		Name: spec.Name, TypeLine: "Vanguard", OracleID: oracle,
		HandModifier: hand, LifeModifier: life,
	})
	var id uuid.UUID
	g.WithWriteLock(func() {
		v, ok := g.VanguardOf(p.ID)
		if !ok {
			t.Fatalf("%s was not given to seat %d", spec.Name, p.Seat)
		}
		id = v.InstanceID
	})
	return id
}
