package game

import "testing"

// planeswalk_named_test.go — S82 seam S10-05 (#6479): "Planeswalk to <a
// named plane>" outside a Planechase game, and a standing right over the
// sideboard's own cards (planeswalk_named.go, PermissionFilter.SideboardCardsOnly).

const s1005Plane = "test-s1005-plane"

func TestS1005PlaneswalkToACatalogPlaneOutsidePlanechase(t *testing.T) {
	prev := CatalogCardPool
	CatalogCardPool = fakeCatalogPool{cards: []Card{
		{Name: "Test Plane", TypeLine: "Plane — Testland", OracleID: s1005Plane},
		{Name: "Test Bear", TypeLine: "Creature — Bear", OracleID: "test-s1005-bear"},
	}}
	t.Cleanup(func() { CatalogCardPool = prev })
	g := newActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		if g.PlaneswalkToCatalogPlaneForEffect(me.ID, "test-s1005-bear") || g.Planechase != nil {
			t.Fatal("planeswalked to a card that is not a plane")
		}
		if !g.PlaneswalkToCatalogPlaneForEffect(me.ID, s1005Plane) {
			t.Fatal("did not planeswalk")
		}
		if !g.PlanarDieAbsentForEffect() || g.PlanarDieOfferLocked() != nil || g.PlanarDieCostLocked() != "" {
			t.Error("a planar die is offered outside Planechase")
		}
		if g.Planechase.Controller != g.Seats[g.Turn.ActiveSeat].ID {
			t.Error("the planar controller is not the active player")
		}
		// Again: the first plane is planeswalked away from, to the bottom of
		// the (otherwise empty) planar deck, and a new one is face up.
		if !g.PlaneswalkToCatalogPlaneForEffect(me.ID, s1005Plane) {
			t.Fatal("did not planeswalk again")
		}
	})
	if up := g.PlanarFaceUpCards(); len(up) != 1 || up[0].Name != "Test Plane" {
		t.Fatalf("face up %+v", up)
	}
	if n := len(g.PlanarDeckCards()); n != 1 {
		t.Errorf("planar deck %d, want the plane left behind", n)
	}
	to := 0
	for _, ev := range g.Events {
		if ev.Kind == EventPlaneswalkTo {
			to++
		}
	}
	if to != 2 {
		t.Errorf("%d planeswalk_to events, want 2", to)
	}
	restored := strictRestoreMidPrompt(t, g)
	if !restored.PlanarDieAbsentForEffect() || len(restored.PlanarFaceUpCards()) != 1 {
		t.Error("a restore lost the planar state")
	}
}

func TestS1005SideboardCardsOnlyFilter(t *testing.T) {
	f := PermissionFilter{NonLandOnly: true, SideboardCardsOnly: true}
	side := Card{Name: "Side", TypeLine: "Sorcery", IsSideboard: true}
	named := Card{Name: "Named", TypeLine: "Sorcery"}
	land := Card{Name: "Land", TypeLine: "Land", IsSideboard: true}
	if !f.Matches(side) || f.Matches(named) || f.Matches(land) {
		t.Errorf("matches: side %v, database card %v, land %v", f.Matches(side), f.Matches(named), f.Matches(land))
	}
}
