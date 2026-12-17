package oracletext

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

func TestFromIndexAnswersEachPrintedFace(t *testing.T) {
	single, double := uuid.New(), uuid.New()
	idx := cards.NewIndex()
	idx.Put(cards.Card{ID: uuid.New(), OracleID: single, Name: "Plain", OracleText: "Draw a card."})
	idx.Put(cards.Card{ID: uuid.New(), OracleID: double, Name: "Front // Back", CardFaces: []cards.CardFace{
		{Name: "Front", OracleText: "Front text."}, {Name: "Back", OracleText: "Back text."},
	}})
	src := FromIndex(idx)
	if c, ok := src(single); !ok || len(c.Faces) != 1 || c.Faces[0].Text != "Draw a card." {
		t.Errorf("single-faced card = %+v, %v", c, ok)
	}
	if c, ok := src(double); !ok || len(c.Faces) != 2 || c.Faces[1] != (Face{Name: "Back", Text: "Back text."}) {
		t.Errorf("two-faced card = %+v, %v", c, ok)
	}
	if _, ok := src(uuid.New()); ok {
		t.Error("an unknown oracle id answered")
	}
}
