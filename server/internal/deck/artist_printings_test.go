package deck

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// artist_printings_test.go — S82 GAP12 (#6479): a card's printing by a
// named illustrator, for Greatest Show in the Multiverse's naming pick.

func TestPrintingByArtistTakesThatArtistsPrinting(t *testing.T) {
	idx := cards.NewIndex()
	first := collectionIndexCard("Spark", "Instant", "normal", true)
	first.Artist = "Bo"
	second := first
	second.ID = uuid.New()
	second.CollectorNo = "2"
	second.Artist = "Ana & Cy"
	idx.Put(first)
	idx.Put(second)
	idx.Put(collectionIndexCard("Spark Token", "Token Creature — Elemental", "token", true))
	col := NewCollection(idx)

	for _, artist := range []string{"Ana", "cy", " Ana "} {
		c, ok := col.PrintingByArtist("spark", artist)
		if !ok || c.ScryfallID != second.ID.String() || c.PrintedArtist() != "Ana & Cy" {
			t.Errorf("PrintingByArtist(spark, %q) = %v %v (artist %q)", artist, c.ScryfallID, ok, c.PrintedArtist())
		}
	}
	if c, ok := col.PrintingByArtist("Spark", "Bo"); !ok || c.ScryfallID != first.ID.String() {
		t.Errorf("Bo's printing: %v %v", c.ScryfallID, ok)
	}
	if _, ok := col.PrintingByArtist("Spark", "Dee"); ok {
		t.Error("a printing by an artist who drew none was found")
	}
	if _, ok := col.PrintingByArtist("Spark Token", ""); ok {
		t.Error("a token was found")
	}
}
