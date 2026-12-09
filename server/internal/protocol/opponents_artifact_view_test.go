package protocol

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponents_artifact_view_test.go — the view half of S82 GAP11 seam S11-13
// (#6479, ADR 0106 amendment 2026-12-09): under The Fearsome Flock's LEVEL 4+
// "You may activate abilities of artifacts your opponents control as though
// you control them", the holder's copy of an opponent's Mind Stone marks its
// mana row and its activated row `any_player` (the client's "the viewer may
// activate this row"), with no restriction on the mana, and the holder's
// digest lists the mana row. The controller's copy is the public row, and
// below the band nothing changes.

const (
	oracleFlockView     = "de5b1984-205f-481b-9c42-d72d69e65308"
	oracleMindStoneView = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

func TestOpponentsArtifactRowsAreTheFlockHoldersToActivate(t *testing.T) {
	g := busyTable(t, 1)
	active := g.Seats[g.Turn.ActiveSeat]
	controller := g.Seats[(g.Turn.ActiveSeat+1)%4]
	flock := put(g.Battlefield, active, game.Card{Name: "The Fearsome Flock", TypeLine: "Legendary Creature — Bird", OracleID: oracleFlockView, Power: 2, Toughness: 3})
	stone := put(g.Battlefield, controller, game.Card{Name: "Mind Stone", TypeLine: "Artifact", OracleID: oracleMindStoneView})
	knowTheTable(g)
	setLevel := func(n int) {
		g.WithWriteLock(func() {
			if err := g.AddCounterForEffect(flock, game.CounterLevel, n); err != nil {
				t.Fatalf("level counters: %v", err)
			}
		})
	}
	setLevel(3)
	if row := manaRowOf(t, ViewOfGameFor(g, active.ID.String()), stone); row.AnyPlayer {
		t.Fatal("below LEVEL 4 the opponent's Mind Stone row is the Flock holder's")
	}
	setLevel(1)
	av := ViewOfGameFor(g, active.ID.String())
	row := manaRowOf(t, av, stone)
	if !row.AnyPlayer || len(row.Restrictions) != 0 {
		t.Errorf("the holder's mana row = %+v, want any_player with no restriction", row)
	}
	c := cardInFrame(av, stone.String())
	if c == nil || len(c.ActivatedAbilities) != 1 || !c.ActivatedAbilities[0].AnyPlayer {
		t.Errorf("the holder's activated rows = %+v, want the draw row marked any_player", c)
	}
	if av.LegalActions == nil {
		t.Fatal("the active seat got no digest")
	}
	if e := av.LegalActions.Sources[stone.String()]; e == nil || !slices.Equal(e.ManaAbilities, []string{row.Ref}) {
		t.Errorf("holder's digest entry = %+v, want mana_abilities [%s]", e, row.Ref)
	}
	if r := manaRowOf(t, ViewOfGameFor(g, controller.ID.String()), stone); r.AnyPlayer {
		t.Errorf("the controller's copy = %+v, want the public row", r)
	}
}
