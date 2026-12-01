package deck

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// random_name_pool_test.go — Discord, Lord of Disharmony's name pool (ADR
// 0099's 2026-11-30 amendment): every nonland card the catalog implements,
// one entry per name a player could choose that names a spell the copy can be
// cast as (CR 201.4b-d).
func TestCatalogNonlandCardNamesIsTheCatalogsCastableNonlandNames(t *testing.T) {
	idx := cards.NewIndex()
	bolt := collectionIndexCard("Lightning Bolt", "Instant", "normal", true)
	forest := collectionIndexCard("Forest", "Basic Land — Forest", "normal", true)
	uncatalogued := collectionIndexCard("Unbuilt Card", "Sorcery", "normal", true)
	fireIce := collectionIndexCard("Fire // Ice", "Instant // Instant", "split", true)
	fireIce.CardFaces = []cards.CardFace{{Name: "Fire", TypeLine: "Instant"}, {Name: "Ice", TypeLine: "Instant"}}
	delver := collectionIndexCard("Delver of Secrets // Insectile Aberration", "Creature — Human Wizard // Creature — Human Insect", "transform", true)
	delver.CardFaces = []cards.CardFace{{Name: "Delver of Secrets", TypeLine: "Creature — Human Wizard"}, {Name: "Insectile Aberration", TypeLine: "Creature — Human Insect"}}
	mdfc := collectionIndexCard("Bala Ged Recovery // Bala Ged Sanctuary", "Sorcery // Land", "modal_dfc", true)
	mdfc.CardFaces = []cards.CardFace{{Name: "Bala Ged Recovery", TypeLine: "Sorcery"}, {Name: "Bala Ged Sanctuary", TypeLine: "Land"}}
	plane := collectionIndexCard("Some Plane", "Plane — Somewhere", "planar", true)
	for _, c := range []cards.Card{bolt, forest, uncatalogued, fireIce, delver, mdfc, plane} {
		idx.Put(c)
	}
	catalog := map[string]bool{}
	for _, c := range []cards.Card{bolt, forest, fireIce, delver, mdfc, plane} {
		catalog[c.OracleID.String()] = true
	}
	prev := game.IsCatalogCard
	game.IsCatalogCard = func(key string) bool { return catalog[key] }
	t.Cleanup(func() { game.IsCatalogCard = prev })

	got := NewCollection(idx).CatalogNonlandCardNames()
	want := []string{"Bala Ged Recovery", "Delver of Secrets", "Fire", "Ice", "Lightning Bolt"}
	if !slices.Equal(got, want) {
		t.Errorf("pool %v, want %v", got, want)
	}
}
