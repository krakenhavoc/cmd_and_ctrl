package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// rank_collection_test.go — S82 seam S7-21: the Ranks option's card source
// reads the Rank rows (layout "planar", type line "Rank") that no deck,
// wish or planar deck can name, and nothing else.
func TestRankCardsAreTheRankRows(t *testing.T) {
	idx := cards.NewIndex()
	rank := collectionIndexCard("Test Officer (Rank)", "Rank", "planar", false)
	rank.SetCode, rank.SetType = "ounk", "funny"
	idx.Put(rank)
	idx.Put(collectionIndexCard("Lightning Bolt", "Instant", "normal", true))
	idx.Put(collectionIndexCard("Lightning Plane", "Plane — Lightning", "planar", false))
	idx.Put(collectionIndexCard("Test Avatar", "Vanguard", "vanguard", false))
	col := NewCollection(idx)

	got := col.RankCards()
	if len(got) != 1 || got[0].Name != "Test Officer (Rank)" {
		t.Fatalf("RankCards = %v, want the one rank", got)
	}
	if _, ok := col.Named("Test Officer (Rank)"); ok {
		t.Errorf("the collection names a rank")
	}
	for _, v := range col.VanguardCards() {
		if v.Name == "Test Officer (Rank)" {
			t.Errorf("the vanguard pool holds a rank")
		}
	}
}
