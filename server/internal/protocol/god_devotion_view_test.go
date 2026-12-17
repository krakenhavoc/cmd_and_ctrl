package protocol

import "testing"

// #6659: a God's devotion gate crosses on its purpose as
// creature_at_devotion, from the shared constructor and from the inline
// statics alike.
func TestGodDevotionGateCrossesOnThePurpose(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct {
		name, oracle, colors string
		threshold            int
	}{
		{"Heliod, Sun-Crowned", "63e596a2-9126-4af6-8782-c38687d664ad", "W", 5},
		{"Purphoros, God of the Forge", "4fdbbec2-e921-4b63-958d-f9ba1e417197", "R", 5},
	} {
		c := rowsFixtureCard(tc.name, "Legendary Enchantment Creature — God", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		if v.Purpose == nil || v.Purpose.CreatureAtDevotion == nil {
			t.Errorf("%s: no creature_at_devotion", tc.name)
			continue
		}
		if got := *v.Purpose.CreatureAtDevotion; got.Colors != tc.colors || got.Threshold != tc.threshold {
			t.Errorf("%s: creature_at_devotion %+v, want %s %d", tc.name, got, tc.colors, tc.threshold)
		}
	}
}
