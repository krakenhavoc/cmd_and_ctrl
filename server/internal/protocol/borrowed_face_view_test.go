package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP12 (Werewhat, #5465): a back face a card took from another card
// carries that card's printing on the wire, and its image is that printing's
// front image; the host's own face keeps the card's scryfall_id.
func TestViewOfFacesCarriesABorrowedFacesPrinting(t *testing.T) {
	c := &game.Card{
		ScryfallID: "host-print",
		Layout:     game.LayoutTransform,
		Faces: []game.Face{
			{Name: "Werewhat", Borrow: game.FaceBorrow{Borrowed: true, HostLayout: "normal"}},
			{Name: "Wind Drake", Borrow: game.FaceBorrow{Borrowed: true, CatalogKey: "drake", ArtScryfallID: "drake-print"}},
		},
	}
	faces := viewOfFaces(c)
	if len(faces) != 2 {
		t.Fatalf("faces %d, want 2", len(faces))
	}
	if faces[0].ScryfallID != "" || faces[0].Image != "/cards/host-print/image?face=0" {
		t.Errorf("front face %q %q, want the host's own printing", faces[0].ScryfallID, faces[0].Image)
	}
	if faces[1].ScryfallID != "drake-print" || faces[1].Image != "/cards/drake-print/image" {
		t.Errorf("back face %q %q, want the borrowed printing's front image", faces[1].ScryfallID, faces[1].Image)
	}
}
