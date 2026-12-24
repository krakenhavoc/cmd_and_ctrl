package protocol

import "testing"

// #7634: Windfall crosses with discards_hand, on its holder's view and on
// nobody else's. Declaring it is not a price.
func TestDiscardsHandCrossesToTheHolderAlone(t *testing.T) {
	g := buildActiveGame(t)
	me, other := g.Seats[0], g.Seats[1]
	windfall := rowsFixtureCard("Windfall", "Sorcery", "08becc07-28bc-4a2f-a6b0-28a2998d2f50", me.ID)
	windfall.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(windfall) })
	g.BumpLayerVersionForTest()

	v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), windfall.InstanceID)
	if v.Purpose == nil || !v.Purpose.DiscardsHand {
		t.Fatalf("Windfall crosses with purpose %+v, want discards_hand", v.Purpose)
	}
	if v.Purpose.Priced() {
		t.Error("a purpose that only names a whole-hand discard reads as priced")
	}
	for _, c := range seatZones(ViewOfGameFor(g, other.ID.String()), me.ID.String()).Cards {
		if c.Purpose != nil {
			t.Errorf("an opponent is sent the purpose %+v of a card in hand", *c.Purpose)
		}
	}
}
