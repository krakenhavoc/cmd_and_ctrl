package protocol

import (
	"testing"
)

// #6659: Goreclaw's discount crosses on its card, in the command zone the
// bot casts it from, and declaring it is not a price.
func TestCastDiscountCrossesFromTheCommandZone(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	bear := rowsFixtureCard("Goreclaw, Terror of Qal Sisma", "Legendary Creature — Bear", "befb211f-37ca-4083-98d4-9ff1f28be3f2", me.ID)
	bear.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Command.PushTop(bear) })
	g.BumpLayerVersionForTest()

	for _, s := range ViewOfGameFor(g, me.ID.String()).Seats {
		if s.ID != me.ID.String() {
			continue
		}
		v := findCardView(t, s.Command, bear.InstanceID)
		if v == nil || v.Purpose == nil || v.Purpose.CastDiscount == nil {
			t.Fatalf("Goreclaw crosses with no cast_discount: %+v", v)
		}
		if got, want := *v.Purpose.CastDiscount, (CastDiscountView{Amount: 2, Types: "creature", MinPower: 4}); got != want {
			t.Errorf("cast_discount %+v, want %+v", got, want)
		}
		if v.Purpose.Priced() {
			t.Error("a purpose that only names a discount reads as priced")
		}
	}
}
