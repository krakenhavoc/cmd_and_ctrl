package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tap79: delve's payment order (the client's "Choose for me", ADR 0100
// owner decision 2) keeps back a graveyard card with an ability that
// works from the graveyard (CR 113.6), as it already kept back one with
// flashback. Rotting Rats' unearth (CR 702.84a) and Bloodghast's
// landfall return are a creature's second life; a dead instant has none.
// Before, the oldest card went first, so a Treasure Cruise for one
// delve exiled the Rats ahead of the instant above it.
func TestDelveOrderKeepsCardsThatWorkFromTheGraveyard(t *testing.T) {
	const (
		rottingRatsOracle = "1f361ae9-98a2-40ff-a579-fa5b9f510df4"
		bloodghastOracle  = "e97f9c2b-b41e-4f36-9245-77c0ac125647"
	)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	push := func(name, typeLine, oracle string) uuid.UUID {
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle,
			Owner: me.ID, Controller: me.ID,
		})
		return id
	}
	rats := push("Rotting Rats", "Creature — Zombie Rat", rottingRatsOracle)
	ghast := push("Bloodghast", "Creature — Vampire Spirit", bloodghastOracle)
	instant := push("Dead Instant", "Instant", "")
	cruise := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: cruise, Name: "Treasure Cruise", TypeLine: "Sorcery", ManaCost: "{7}{U}",
		OracleID: effectstest.TreasureCruiseOracle, Owner: me.ID, Controller: me.ID,
	})

	var got []uuid.UUID
	g.ReadSnapshot(func() { got = g.DelveOptionsForEffect(me.ID, cruise) })
	want := []uuid.UUID{instant, rats, ghast}
	if len(got) != len(want) {
		t.Fatalf("delve options = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("delve option %d = %v, want %v (the instant, then Rotting Rats, then Bloodghast): %v", i, got[i], want[i], got)
		}
	}
}
