package protocol

import "testing"

// #7614: a declared discount crosses on its static row as `discounts`, and
// a card's own affinity on its purpose as affinity_for.
func TestSpellDiscountAndAffinityCrossOnTheWire(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	goreclaw := rowsFixtureCard("Goreclaw, Terror of Qal Sisma", "Legendary Creature — Bear", "befb211f-37ca-4083-98d4-9ff1f28be3f2", me.ID)
	emry := rowsFixtureCard("Emry, Lurker of the Loch", "Legendary Creature — Merfolk Wizard", "da3e7d3d-2ca0-40c3-9602-fca37c92f507", me.ID)
	goreclaw.AddKnower(me.ID)
	emry.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(goreclaw); me.Hand.PushTop(emry) })
	g.BumpLayerVersionForTest()
	zones := seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String())

	var got *SpellDiscountView
	for _, r := range findCardView(t, zones, goreclaw.InstanceID).AbilityRows {
		if r.Discounts != nil {
			got = r.Discounts
		}
	}
	if want := (SpellDiscountView{Amount: 2, TypeWords: "Creature", MinPower: 4}); got == nil || *got != want {
		t.Errorf("Goreclaw's discounts = %+v, want %+v", got, want)
	}
	if v := findCardView(t, zones, emry.InstanceID); v.Purpose == nil || v.Purpose.AffinityFor != "Artifact" {
		t.Errorf("Emry's purpose = %+v, want affinity_for Artifact", v.Purpose)
	}
}

// #8288: a colorless discount crosses as `colorless` (Ugin, the Ineffable).
func TestColorlessSpellDiscountCrossesOnTheWire(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	ugin := rowsFixtureCard("Ugin, the Ineffable", "Legendary Planeswalker — Ugin", "18bdc181-9592-4147-81fb-7f83ce137f70", me.ID)
	ugin.AddKnower(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(ugin) })
	g.BumpLayerVersionForTest()
	zones := seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String())

	var got *SpellDiscountView
	for _, r := range findCardView(t, zones, ugin.InstanceID).AbilityRows {
		if r.Discounts != nil {
			got = r.Discounts
		}
	}
	if want := (SpellDiscountView{Amount: 2, Colorless: true}); got == nil || *got != want {
		t.Errorf("Ugin's discounts = %+v, want %+v", got, want)
	}
}
