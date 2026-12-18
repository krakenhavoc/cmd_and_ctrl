package protocol

import "testing"

func TestLandEntryFactsComeFromCatalogShapes(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle, entry string
		bounce              bool
	}{
		{"Chamber", "046f5783-cc7b-416a-8cf6-2bcef9c2cc1a", "tapped", true},
		{"Path", "b473e293-59e3-4e04-acf2-622604aeb25f", "tapped", false},
		{"Tower", "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", "untapped", false},
		{"Conditional checkland", "027dd013-baa7-4111-b3c9-f4d1414e9c45", "", false},
		{"Godless Shrine", "73864fcc-1bde-4bc0-831e-2b93e546e417", "pay_life", false},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		entry, bounce := "", false
		if v.Purpose != nil {
			entry, bounce = v.Purpose.LandEntry, v.Purpose.ReturnsLandOnEntry
		}
		if entry != tc.entry || bounce != tc.bounce {
			t.Errorf("%s: entry %q bounce %v, want %q %v", tc.name, entry, bounce, tc.entry, tc.bounce)
		}
	}
}

// #6654: a fastland's "enters tapped unless you control two or fewer
// other lands" crosses as land_entry_other_lands_at_most 2, with no
// land_entry, since the board decides. A checkland keeps neither.
func TestFastlandEntryCrossesAsItsLandCount(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle string
		atMost       int
	}{
		{"Spirebluff Canal", "eb0d8093-5f93-4b25-9384-08f9731bfb28", 2},
		{"Conditional checkland", "027dd013-baa7-4111-b3c9-f4d1414e9c45", 0},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		var entry string
		var atMost int
		if v.Purpose != nil {
			entry, atMost = v.Purpose.LandEntry, v.Purpose.LandEntryOtherLandsAtMost
		}
		if entry != "" || atMost != tc.atMost {
			t.Errorf("%s: land_entry %q, other lands at most %d; want \"\" and %d", tc.name, entry, atMost, tc.atMost)
		}
	}
}

// #6775: a checkland's "enters tapped unless you control a Plains or an
// Island" crosses as land_entry_unless_land_types "Plains Island", with
// no land_entry; a fastland keeps none.
func TestChecklandEntryCrossesAsItsLandTypes(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle, types string
	}{
		{"Glacial Fortress", "027dd013-baa7-4111-b3c9-f4d1414e9c45", "Plains Island"},
		{"Drowned Catacomb", "819fc966-434e-470f-91e9-a38df974ad17", "Island Swamp"},
		{"Spirebluff Canal", "eb0d8093-5f93-4b25-9384-08f9731bfb28", ""},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		var entry, types string
		if v.Purpose != nil {
			entry, types = v.Purpose.LandEntry, v.Purpose.LandEntryUnlessLandTypes
		}
		if entry != "" || types != tc.types {
			t.Errorf("%s: land_entry %q, unless land types %q; want \"\" and %q", tc.name, entry, types, tc.types)
		}
	}
}

// #6775: a slowland's "enters tapped unless you control two or more
// other lands" crosses as land_entry_other_lands_at_least 2.
func TestSlowlandEntryCrossesAsItsLandCount(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle string
		atLeast      int
	}{
		{"Deserted Beach", "f0ec8681-da50-466b-8cdd-1dc710deccd9", 2},
		{"Spirebluff Canal", "eb0d8093-5f93-4b25-9384-08f9731bfb28", 0},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		var entry string
		var atLeast int
		if v.Purpose != nil {
			entry, atLeast = v.Purpose.LandEntry, v.Purpose.LandEntryOtherLandsAtLeast
		}
		if entry != "" || atLeast != tc.atLeast {
			t.Errorf("%s: land_entry %q, other lands at least %d; want \"\" and %d", tc.name, entry, atLeast, tc.atLeast)
		}
	}
}

// #6765: a battle land's "enters tapped unless you control two or more
// basic lands" crosses as land_entry_basics_at_least 2.
func TestBattleLandEntryCrossesAsItsBasicCount(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle string
		atLeast      int
	}{
		{"Prairie Stream", "5330e24a-8568-446e-840a-594cd08bd1bc", 2},
		{"Deserted Beach", "f0ec8681-da50-466b-8cdd-1dc710deccd9", 0},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		var entry string
		var atLeast int
		if v.Purpose != nil {
			entry, atLeast = v.Purpose.LandEntry, v.Purpose.LandEntryBasicsAtLeast
		}
		if entry != "" || atLeast != tc.atLeast {
			t.Errorf("%s: land_entry %q, basics at least %d; want \"\" and %d", tc.name, entry, atLeast, tc.atLeast)
		}
	}
}
