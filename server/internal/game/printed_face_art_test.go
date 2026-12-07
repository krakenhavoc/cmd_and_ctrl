package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// S82 seam S8-22: a card whose faces carry their own artwork answers art
// questions for the face that is up, a face-down card shows no art, and the
// per-face art survives a clone and a capture → JSON → restore.
func TestPrintedArtReadsTheFaceThatIsUp(t *testing.T) {
	printed := &PrintedFacts{
		IllustrationID: "11111111-1111-4111-8111-111111111111",
		FaceArt: []FaceArtFacts{
			{IllustrationID: "11111111-1111-4111-8111-111111111111", ArtTagged: true},
			{IllustrationID: "22222222-2222-4222-8222-222222222222", ArtTagged: true, ArtTags: []string{"fire"}},
		},
	}
	c := Card{
		Name: "Front", TypeLine: "Sorcery", Layout: "modal_dfc",
		Faces:   []Face{{Name: "Front", TypeLine: "Sorcery"}, {Name: "Back", TypeLine: "Land"}},
		Printed: printed,
	}
	if shows, known := c.PrintedArtShows("fire"); shows || !known {
		t.Errorf("front face: shows %v known %v, want false true", shows, known)
	}
	c.SetFace(1)
	if shows, known := c.PrintedArtShows("fire"); !shows || !known {
		t.Errorf("back face: shows %v known %v, want true true", shows, known)
	}

	partly := c
	partly.Printed = &PrintedFacts{FaceArt: []FaceArtFacts{{ArtTagged: true}, {IllustrationID: "33333333-3333-4333-8333-333333333333"}}}
	if partly.PrintedArtTagged() {
		t.Error("an untagged back face read as tagged")
	}

	down := Card{Name: "Bear", Printed: &PrintedFacts{ArtTagged: true, ArtTags: []string{"fire"}}}
	down.SetFaceDown(FaceDownMorphed)
	if shows, known := down.PrintedArtShows("fire"); shows || known {
		t.Errorf("face-down card: shows %v known %v, want false false", shows, known)
	}

	if (&PrintedFacts{FaceArt: []FaceArtFacts{{}}}).Empty() {
		t.Error("face art alone read as empty")
	}
	q := printed.Clone()
	q.FaceArt[1].ArtTags[0] = "changed"
	if printed.FaceArt[1].ArtTags[0] != "fire" {
		t.Error("the clone shares FaceArt with the original")
	}

	g := newActiveGame(t)
	me := g.Seats[0]
	on := Card{InstanceID: uuid.New(), Name: "Front", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID, Printed: printed}
	g.Battlefield.Cards = append(g.Battlefield.Cards, on)
	_, restored := roundTrip(t, g)
	got, ok := battlefieldCardByID(restored, on.InstanceID)
	if !ok || !reflect.DeepEqual(got.Printed, printed) {
		t.Errorf("restored Printed = %+v, want %+v", got.Printed, printed)
	}
}
