package protocol

import "testing"

// #6639: a hand card with a mana flashback cost says so on the wire; a
// flashback that sacrifices (Cabal Therapy) and a card with none do not.
func TestHandCardCarriesItsFlashbackCost(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, typeLine, oracle, want string
		life                         int
	}{
		{"Strike It Rich", "Sorcery", "c34c17c7-3827-49a2-be25-67f44fdfe150", "{2}{R}", 0},
		{"Cabal Therapy", "Sorcery", "018107d1-ebf7-4657-bc91-c8374af55cc5", "", 0},
		{"Tower", "Land", "0895c9b7-ae7d-4bb3-af17-3b75deb50a25", "", 0},
		// #7242: mana and life cross, the life in flashback_life.
		{"Deep Analysis", "Sorcery", "579cbd92-797f-4cdf-91ed-fca7a523eae5", "{1}{U}", 3},
	} {
		c := rowsFixtureCard(tc.name, tc.typeLine, tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		if v.FlashbackCost != tc.want {
			t.Errorf("%s in hand: flashback_cost %q, want %q", tc.name, v.FlashbackCost, tc.want)
		}
		if v.FlashbackLife != tc.life {
			t.Errorf("%s in hand: flashback_life %d, want %d", tc.name, v.FlashbackLife, tc.life)
		}
	}
}

// In the graveyard the cost is an offer (alternative_costs), and the
// hand field stays off.
func TestGraveyardCardCarriesNoFlashbackCost(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	c := rowsFixtureCard("Strike It Rich", "Sorcery", "c34c17c7-3827-49a2-be25-67f44fdfe150", me.ID)
	g.WithWriteLock(func() { me.Graveyard.PushTop(c) })
	g.BumpLayerVersionForTest()
	v := findCardView(t, ViewOfGameFor(g, me.ID.String()).Seats[0].Graveyard, c.InstanceID)
	if v.FlashbackCost != "" {
		t.Errorf("graveyard flashback_cost %q, want none", v.FlashbackCost)
	}
}
