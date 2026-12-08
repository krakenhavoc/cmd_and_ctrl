package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// catalog_card_pool_test.go — the S7-17 pool (#6479): every collectible card
// the catalog implements, with the facts a random conjure filters on, and a
// template only for a catalog card.
func TestCatalogCardPoolIsTheCatalogsCollectibleCards(t *testing.T) {
	idx := cards.NewIndex()
	bears := collectionIndexCard("Grizzly Bears", "Creature — Bear", "normal", true)
	bears.ManaCost = "{1}{G}"
	ogre := collectionIndexCard("Gray Ogre", "Creature — Ogre", "normal", true)
	ogre.ManaCost = "{2}{R}"
	unbuilt := collectionIndexCard("Unbuilt Bear", "Creature — Bear", "normal", true)
	unbuilt.ManaCost = "{1}{G}"
	plane := collectionIndexCard("Some Plane", "Plane — Somewhere", "planar", true)
	for _, c := range []cards.Card{bears, ogre, unbuilt, plane} {
		idx.Put(c)
	}
	catalog := map[string]bool{}
	for _, c := range []cards.Card{bears, ogre, plane} {
		catalog[c.OracleID.String()] = true
	}
	prev := game.IsCatalogCard
	game.IsCatalogCard = func(key string) bool { return catalog[key] }
	t.Cleanup(func() { game.IsCatalogCard = prev })

	col := NewCollection(idx)
	facts := col.CatalogCardFacts()
	if len(facts) != 2 {
		t.Fatalf("pool %+v, want Grizzly Bears and Gray Ogre only", facts)
	}
	mv2 := game.CatalogCardFilter{CardType: "creature", ManaValue: 2, HasManaValue: true}
	var matched []string
	for _, f := range facts {
		if mv2.Matches(f) {
			matched = append(matched, f.OracleID)
		}
	}
	if len(matched) != 1 || matched[0] != bears.OracleID.String() {
		t.Fatalf("creature MV 2 matched %v, want only Grizzly Bears", matched)
	}
	tpl, ok := col.CatalogCardTemplate(bears.OracleID.String())
	if !ok || tpl.Name != "Grizzly Bears" || tpl.OracleID != bears.OracleID.String() {
		t.Fatalf("template %q ok=%v, want Grizzly Bears", tpl.Name, ok)
	}
	if _, ok := col.CatalogCardTemplate(unbuilt.OracleID.String()); ok {
		t.Fatal("an uncatalogued card must have no template")
	}
}

// TestCatalogCardPoolFactsCarryTheS803Fields is S82 GAP8 seam S8-03: the
// pool's facts carry what only the index record holds (the formats a card is
// legal or restricted in, the set it was first printed in, the game-changer
// flag) beside the template's name and colours.
func TestCatalogCardPoolFactsCarryTheS803Fields(t *testing.T) {
	idx := cards.NewIndex()
	crypt := collectionIndexCard("Grim Crypt", "Legendary Creature — Zombie", "normal", true)
	crypt.ManaCost = "{U}{B}{R}"
	crypt.Colors = []string{"U", "B", "R"}
	crypt.Legalities = map[string]string{"vintage": "restricted", "legacy": "banned", "commander": "legal", "standard": "not_legal"}
	crypt.GameChanger = true
	crypt.PrintedInSets = []string{"aaa", "ecl"}
	idx.Put(crypt)
	prev := game.IsCatalogCard
	game.IsCatalogCard = func(key string) bool { return key == crypt.OracleID.String() }
	t.Cleanup(func() { game.IsCatalogCard = prev })

	facts := NewCollection(idx).CatalogCardFacts()
	if len(facts) != 1 {
		t.Fatalf("pool %+v, want the one card", facts)
	}
	f := facts[0]
	if f.Name != "Grim Crypt" || len(f.Colors) != 3 || !f.GameChanger || f.OriginalSet != crypt.OriginalSetCode {
		t.Errorf("facts %+v", f)
	}
	if len(f.Legal) != 2 || f.Legal[0] != "commander" || f.Legal[1] != "vintage" {
		t.Errorf("legal in %v, want commander and vintage (legal or restricted)", f.Legal)
	}
	grixis := game.CatalogCardFilter{Colors: []string{"U", "B", "R"}, HasColors: true, LegalIn: []string{"vintage"}, GameChanger: true, NameContains: "crypt"}
	if !grixis.Matches(f) {
		t.Error("a Vintage-legal Grixis game changer with \"crypt\" in its name does not match")
	}
	if !(game.CatalogCardFilter{InSet: "ECL"}).Matches(f) || (game.CatalogCardFilter{InSet: "bbb"}).Matches(f) {
		t.Errorf("printed in %v: the set filter reads it wrong", f.Sets)
	}
}
