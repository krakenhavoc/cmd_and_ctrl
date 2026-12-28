package protocol

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7442: March from Velis Vel crosses with every nonbasic land type as
// needs_land_types, on its holder's view and on nobody else's. Declaring it
// is not a price.
func TestNeedsLandTypesCrossesToTheHolderAlone(t *testing.T) {
	g := buildActiveGame(t)
	me, other := g.Seats[0], g.Seats[1]
	march := rowsFixtureCard("March from Velis Vel", "Sorcery", "25ba6f57-3d50-4c3e-ab55-284e91d684a6", me.ID)
	march.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(march) })
	g.BumpLayerVersionForTest()

	v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), march.InstanceID)
	if v.Purpose == nil {
		t.Fatal("March from Velis Vel crosses with no purpose")
	}
	got := strings.Fields(v.Purpose.NeedsLandTypes)
	if len(got) != len(game.LandTypes)-len(game.BasicLandTypes) {
		t.Errorf("needs_land_types %q, want every nonbasic land type", got)
	}
	for _, lt := range got {
		if !game.IsLandType(lt) || game.IsBasicLandType(lt) {
			t.Errorf("needs_land_types names %q, which is no nonbasic land type", lt)
		}
	}
	// #9174: and that its lands become copies of the target.
	if !v.Purpose.LandsBecomeCopies {
		t.Error("March from Velis Vel crosses without lands_become_copies")
	}
	if v.Purpose.Priced() {
		t.Error("a purpose that only names a need reads as priced")
	}
	for _, c := range seatZones(ViewOfGameFor(g, other.ID.String()), me.ID.String()).Cards {
		if c.Purpose != nil {
			t.Errorf("an opponent is sent the purpose %+v of a card in hand", *c.Purpose)
		}
	}
}

// A land that is every nonbasic land type through its own static carries
// them on its type line, where the bot reads them.
func TestPlanarNexusTypeLineNamesNonbasicLandTypes(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	nexus := rowsFixtureCard("Planar Nexus", "Land", "26005003-afcb-4c32-a760-be950246ff0f", me.ID)
	nexus.AddKnower(me.ID)
	g.WithWriteLock(func() { g.Battlefield.PushTop(nexus) })
	g.BumpLayerVersionForTest()
	view := ViewOfGameFor(g, me.ID.String())
	c := findCardView(t, view.Battlefield, nexus.InstanceID)
	if words := " " + c.TypeLine + " "; !strings.Contains(words, " Gate ") || !strings.Contains(words, " Power-Plant ") {
		t.Errorf("Planar Nexus' type line is %q, want its nonbasic land types", c.TypeLine)
	}
}
