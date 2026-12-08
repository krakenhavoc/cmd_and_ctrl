package protocol

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// companion_old_view_test.go — S82 GAP10 seam S10-03: a companion with
// Old Companion carries its cast stamps for its owner alone.

const oldCompanionTestOracle = "00000000-0000-0000-0000-00000000c003"

func oldCompanionViewGame(t *testing.T) (*game.Game, uuid.UUID) {
	t.Helper()
	prev := game.CatalogOldCompanion
	game.CatalogOldCompanion = func(key string) bool { return key == oldCompanionTestOracle }
	t.Cleanup(func() { game.CatalogOldCompanion = prev })
	g := game.NewGame()
	var id uuid.UUID
	for i := 0; i < 2; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if i == 0 {
			c := game.NewCard("The Companion of the Wilds", uuid.Nil)
			c.OracleID = oldCompanionTestOracle
			c.TypeLine = "Legendary Creature — Beast Noble"
			c.ManaCost = "{5}"
			c.Power, c.Toughness = 3, 3
			c.IsCompanion = true
			id = c.InstanceID
			deck = append(deck, c)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.StartWithSource(nil); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	return g, id
}

func TestOldCompanionCastStampIsTheOwners(t *testing.T) {
	g, id := oldCompanionViewGame(t)
	g.WithWriteLock(func() {
		g.Turn.ActiveSeat = 0
		g.Turn.PriorityHolder = 0
	})
	owner, opp := g.Seats[0].ID.String(), g.Seats[1].ID.String()
	for _, tc := range []struct {
		viewer string
		want   bool
	}{
		{owner, true},
		{opp, false},
		{SpectatorViewerID, false},
	} {
		v := ViewOfGameFor(g, tc.viewer)
		c := v.Seats[0].Companion
		if c == nil || c.InstanceID != id.String() {
			t.Fatalf("viewer %s: no companion on seat 0", tc.viewer)
		}
		if c.CastableHere != tc.want {
			t.Errorf("viewer %s: castable_here %v, want %v", tc.viewer, c.CastableHere, tc.want)
		}
	}
}
