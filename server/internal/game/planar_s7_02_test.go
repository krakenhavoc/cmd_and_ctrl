package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// planar_s7_02_test.go — seam S7-02 (#6479): the planar type-line readers
// accept the Secret Lair planes' mixed-case spelling and a Kindred plane,
// and never read a planeswalker or a Rank card as planar.
func TestS702PlanarTypeLines(t *testing.T) {
	for _, tc := range []struct {
		line        string
		plane, phen bool
	}{
		{"Plane — Zendikar", true, false},
		{"pLAnE — sECreT LaIR", true, false},
		{"Kindred Plane — New Coopenna Pigeon", true, false},
		{"Phenomenon", false, true},
		{"pHeNoMeNoN", false, true},
		{"Planeswalker — Duck", false, false},
		{"Legendary Planeswalker — Jace", false, false},
		{"Rank", false, false},
		{"", false, false},
	} {
		if got := IsPlaneTypeLine(tc.line); got != tc.plane {
			t.Errorf("IsPlaneTypeLine(%q) = %v", tc.line, got)
		}
		if got := IsPhenomenonTypeLine(tc.line); got != tc.phen {
			t.Errorf("IsPhenomenonTypeLine(%q) = %v", tc.line, got)
		}
	}
	if !isPhenomenonCard(&Card{TypeLine: "PHENOMENON"}) || isPhenomenonCard(&Card{TypeLine: "pLAnE — sECreT LaIR"}) {
		t.Error("isPhenomenonCard misreads a mixed-case type line")
	}
}

// Seam S7-02: every roll of the planar die this turn is counted by roller,
// the special action and an effect's roll alike (the special action's own
// cost count leaves the effect's roll out), the count is 0 on the next
// turn, and it survives a restore.
func TestS702PlanarDieRollsAreCountedByRollerThisTurn(t *testing.T) {
	g, p := planechaseMain(t)
	other := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if err := rollPlanarDie(g, p); err != nil {
		t.Fatalf("roll: %v", err)
	}
	g.WithWriteLock(func() {
		g.PendingTriggers = nil
		if err := g.RollPlanarDieForEffect(p.ID, uuid.Nil); err != nil {
			t.Fatalf("RollPlanarDieForEffect: %v", err)
		}
		if err := g.RollPlanarDieForEffect(other.ID, uuid.Nil); err != nil {
			t.Fatalf("RollPlanarDieForEffect: %v", err)
		}
	})
	if got := g.PlanarDieRolledThisTurnByForEffect(p.ID); got != 2 {
		t.Errorf("active player rolled %d times, want 2", got)
	}
	if got := g.PlanarDieRolledThisTurnByForEffect(other.ID); got != 1 {
		t.Errorf("other player rolled %d times, want 1", got)
	}
	if g.Planechase.DieRolls != 1 {
		t.Errorf("DieRolls = %d, want the one special action", g.Planechase.DieRolls)
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	if got := r.PlanarDieRolledThisTurnByForEffect(p.ID); got != 2 {
		t.Errorf("restored count %d, want 2", got)
	}
	if c := clonePlanechase(g.Planechase); &c.Rolled[0] == &g.Planechase.Rolled[0] {
		t.Error("the clone shares the roll counts")
	}
	g.WithWriteLock(func() { g.PendingTriggers = nil })
	for len(g.StackMeta) > 0 {
		resolveTop(t, g)
	}
	advanceOneTurn(t, g)
	if got := g.PlanarDieRolledThisTurnByForEffect(p.ID); got != 0 {
		t.Errorf("next turn the count is %d, want 0", got)
	}
}
