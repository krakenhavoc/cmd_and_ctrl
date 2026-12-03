package deck

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planar_s7_02_test.go — seam S7-02 (#6479, owner answer Q1 (a)): the
// Unknown Event playtest planes and the Secret Lair planes are in the
// communal deck's source like any plane. A Secret Lair plane is printed
// only in a memorabilia set, one spells its type line in mixed case, and
// one playtest plane is a Kindred plane; none of them, nor a Rank card
// (also layout "planar"), is ever in the outside-the-game pool.
func TestS702PlaytestAndSecretLairPlanesAreInThePlanarSource(t *testing.T) {
	idx := newPlanarIndex(t)
	col := NewCollection(idx)

	planes := col.PlanarCards(game.PlanarPlanes)
	var names []string
	for _, c := range planes {
		names = append(names, c.Name)
	}
	joined := strings.Join(names, ",")
	for _, want := range []string{"Bagel Valley", "We Hope You Like Squirrels", "sAnS mERcY", "New Coopenna"} {
		if !strings.Contains(joined, want) {
			t.Errorf("planes = %v, missing %s", names, want)
		}
	}
	if strings.Contains(joined, "Captain (Rank)") || strings.Contains(joined, "Fractured Realities") || strings.Contains(joined, "Memorabilia Token") {
		t.Errorf("planes = %v, holds a card that is not a plane", names)
	}
	if got := col.PlanarCards(game.PlanarPhenomena); len(got) != 1 || got[0].Name != "Fractured Realities" {
		t.Errorf("phenomena = %v, want Fractured Realities", got)
	}
	for _, n := range []string{"Bagel Valley", "New Coopenna", "Captain (Rank)", "We Hope You Like Squirrels", "sAnS mERcY", "Fractured Realities"} {
		if _, ok := col.Named(n); ok {
			t.Errorf("the outside-the-game pool hands out %s", n)
		}
	}
}

func newPlanarIndex(t *testing.T) *cards.Index {
	t.Helper()
	idx := cards.NewIndex()
	playtest := func(name, typeLine string) cards.Card {
		c := collectionIndexCard(name, typeLine, "planar", false)
		c.SetCode, c.SetType = "ounk", "funny"
		return c
	}
	secretLair := func(name, typeLine string) cards.Card {
		c := collectionIndexCard(name, typeLine, "planar", false)
		c.SetCode, c.SetType = "pssc", "memorabilia"
		return c
	}
	idx.Put(playtest("Bagel Valley", "Plane — Lorwyn"))
	idx.Put(playtest("New Coopenna", "Kindred Plane — New Coopenna Pigeon"))
	idx.Put(playtest("Fractured Realities", "Phenomenon"))
	idx.Put(playtest("Captain (Rank)", "Rank"))
	idx.Put(secretLair("We Hope You Like Squirrels", "Plane — Secret Lair"))
	idx.Put(secretLair("sAnS mERcY", "pLAnE — sECreT LaIR"))
	tok := secretLair("Memorabilia Token", "Plane — Nowhere")
	tok.Layout = "token"
	idx.Put(tok)
	return idx
}
