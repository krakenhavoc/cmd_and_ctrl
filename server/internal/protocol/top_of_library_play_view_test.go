package protocol

import (
	"testing"

	"github.com/google/uuid"
)

// #8393: a card's own top-of-library permission crosses on its purpose as
// top_of_library_play, wherever the card is, projected from the
// permission's filter.
func TestTopOfLibraryPlayCrossesOnTheWire(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	cases := []struct {
		name, typeLine, oracle string
		want                   TopOfLibraryPlayView
	}{
		{"Mystic Forge", "Artifact", "994bc16d-fdc6-475c-96df-beeb4d5aa03e", TopOfLibraryPlayView{Spells: true, Types: "artifact colorless"}},
		{"Future Sight", "Enchantment", "93a0e938-b916-47ec-9803-369e885e253c", TopOfLibraryPlayView{Lands: true, Spells: true}},
		{"Courser of Kruphix", "Enchantment Creature — Centaur", "46779609-4fa7-4fd2-b5b4-7d4d749339e6", TopOfLibraryPlayView{Lands: true}},
		// "Historic lands and historic spells": a clause the summary does not say.
		{"Crystal Skull, Isu Spyglass", "Legendary Artifact", "b1f8eb7b-7e01-4bf8-a557-64e16a6052af", TopOfLibraryPlayView{Lands: true, Spells: true, Narrow: true}},
		{"Vizier of the Menagerie", "Creature — Naga Cleric", "4f890d42-e4f1-4eed-aa6c-718865de8927", TopOfLibraryPlayView{Spells: true, Types: "creature"}},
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
		if v.Purpose == nil || v.Purpose.TopOfLibraryPlay == nil || *v.Purpose.TopOfLibraryPlay != c.want {
			var got any
			if v.Purpose != nil {
				got = v.Purpose.TopOfLibraryPlay
			}
			t.Errorf("%s: top_of_library_play = %+v, want %+v", c.name, got, c.want)
		}
		if v.Purpose.Priced() {
			t.Errorf("%s: the projection alone makes its purpose priced", c.name)
		}
	}
}
