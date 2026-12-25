package protocol

import "testing"

// #8246: a land whose entry condition fits a field the bot already reads
// crosses with that field, through its real catalog row. The AFR creature
// lands' "if you control two or more other lands, this land enters
// tapped" is a fastland's "unless one or fewer"; the bond lands' "unless
// you have two or more opponents" has a field of its own.
func TestConditionalLandEntriesCrossThroughTheirRows(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle string
		atMost, opps int
		types        string
	}{
		{name: "Den of the Bugbear", oracle: "f451b8f0-1ff5-4e8d-9f30-9352d83ed687", atMost: 1},
		{name: "Hall of Storm Giants", oracle: "087c8c0e-a91c-4e3c-8387-9312db01f343", atMost: 1},
		{name: "Hive of the Eye Tyrant", oracle: "d17163d4-dd43-4de6-b7cf-576448160b7f", atMost: 1},
		{name: "Lair of the Hydra", oracle: "126e9140-2c05-4c00-8b01-5653456c736a", atMost: 1},
		{name: "Cave of the Frost Dragon", oracle: "1e4146d2-cfa0-4f5e-9761-3c83519b90c3", atMost: 1},
		{name: "Thran Portal", oracle: "926ce6a2-7bdd-4380-ac65-bc902ba0c284", atMost: 2},
		{name: "Shifting Woodland", oracle: "7c2a4fe5-43e8-4e20-bef2-0278d18afc4b", types: "Forest"},
		{name: "Monumental Henge", oracle: "c48df45c-3513-4d56-aed6-30c2f3a759cd", types: "Plains"},
		{name: "Morphic Pool", oracle: "bd004c9d-771e-4e63-a97d-a2259c096af8", opps: 2},
		{name: "Bountiful Promenade", oracle: "761cb262-f83b-4a99-9345-b773182a7671", opps: 2},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		if v.Purpose == nil {
			t.Errorf("%s: no purpose; want its land entry", tc.name)
			continue
		}
		p := v.Purpose
		if p.LandEntry != "" || p.LandEntryOtherLandsAtMost != tc.atMost || p.LandEntryOpponentsAtLeast != tc.opps || p.LandEntryUnlessLandTypes != tc.types {
			t.Errorf("%s: land_entry %q, other_lands_at_most %d, opponents_at_least %d, unless_land_types %q; want \"\", %d, %d, %q",
				tc.name, p.LandEntry, p.LandEntryOtherLandsAtMost, p.LandEntryOpponentsAtLeast, p.LandEntryUnlessLandTypes, tc.atMost, tc.opps, tc.types)
		}
	}
}
