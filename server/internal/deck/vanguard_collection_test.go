package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// vanguard_collection_test.go — ADR 0232 §§4–5: the Vanguard option's
// card source reads the vanguard rows no deck can name, with their printed
// modifiers, and nothing else.
func TestVanguardCardsAreTheVanguardRowsWithTheirModifiers(t *testing.T) {
	idx := cards.NewIndex()
	avatar := collectionIndexCard("Test Avatar", "Vanguard", "vanguard", false)
	avatar.SetType = "vanguard"
	avatar.HandModifier, avatar.LifeModifier = "+2", "-3"
	idx.Put(avatar)
	idx.Put(collectionIndexCard("Lightning Bolt", "Instant", "normal", true))
	idx.Put(collectionIndexCard("Lightning Plane", "Plane — Lightning", "planar", false))
	col := NewCollection(idx)

	got := col.VanguardCards()
	if len(got) != 1 || got[0].Name != "Test Avatar" {
		t.Fatalf("VanguardCards = %v, want the one vanguard", got)
	}
	if got[0].HandModifier != 2 || got[0].LifeModifier != -3 {
		t.Errorf("modifiers hand %d life %d, want +2 and -3", got[0].HandModifier, got[0].LifeModifier)
	}
	// No deck or wish can name one.
	if _, ok := col.Named("Test Avatar"); ok {
		t.Errorf("the collection names a vanguard")
	}
	if n := printedModifier("+0"); n != 0 {
		t.Errorf("printedModifier(+0) = %d", n)
	}
	if n := printedModifier(""); n != 0 {
		t.Errorf("printedModifier(\"\") = %d", n)
	}
}
