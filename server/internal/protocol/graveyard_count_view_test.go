package protocol

import (
	"testing"

	"github.com/google/uuid"
)

// #9163: a card's own graveyard-count static crosses on its purpose as
// graveyard_count, wherever the card is, projected from the static.
func TestGraveyardCountCrossesOnTheWire(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	cases := []struct {
		name, typeLine, oracle string
		want                   *GraveyardCountView
	}{
		{"Grim Flayer", "Creature — Human Warrior", "21254bdb-7b1f-4ac6-8fdd-f0ac2c35f47d", &GraveyardCountView{CardTypes: 4, Power: 2, Toughness: 2}},
		// Threshold's +1/+1 and first strike: one count, the P/T summed.
		{"Battlewise Aven", "Creature — Bird Soldier", "f165e482-5b87-4062-87ac-bbe8303f74c9", &GraveyardCountView{Cards: 7, Power: 1, Toughness: 1}},
		{"Mystic Forge", "Artifact", "994bc16d-fdc6-475c-96df-beeb4d5aa03e", nil},
	}
	ids := make([]uuid.UUID, len(cases))
	for i, c := range cases {
		card := rowsFixtureCard(c.name, c.typeLine, c.oracle, me.ID)
		card.AddKnower(me.ID)
		ids[i] = card.InstanceID
		g.WithWriteLock(func() { me.Hand.PushTop(card) })
	}
	g.BumpLayerVersionForTest()
	zones := seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String())
	for i, c := range cases {
		v := findCardView(t, zones, ids[i])
		if v == nil {
			t.Fatalf("%s: not in the hand view", c.name)
		}
		var got *GraveyardCountView
		if v.Purpose != nil {
			got = v.Purpose.GraveyardCount
		}
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: graveyard_count = %+v, want %+v", c.name, got, c.want)
		}
		if v.Purpose.Priced() {
			t.Errorf("%s: the projection alone makes its purpose priced", c.name)
		}
	}
}
