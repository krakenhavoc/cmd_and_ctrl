package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f275_test.go — GAP7 batch f275 (#6479): The Scholar of Seas and
// The Wise Sable. It sits in tests/ru, where shards.txt puts it (roll-up 89).

const (
	f275Scholar = "dc347aad-d6b2-494c-95b7-90c356692a7a"
	f275Sable   = "c0d27f3e-90a4-47f5-bace-9e91d7a05022"
)

var f275ScholarList = map[string]string{
	"b4eafd12-5f3e-43e6-aa0a-6bb5f4f5782b": "Judge of Currents",
	"6b7e6ae4-2ee1-44bf-ac93-79fc87494515": "Merrow Reejerey",
	"cc7f290f-ca00-4285-9bdb-4b4402444f30": "Lord of Atlantis",
	"16aba9af-7a12-4c3d-87eb-06278921cb7c": "Merfolk Sovereign",
	"73f6da1e-b8ce-4b5a-9da0-84ca67adaf1c": "Sygg, River Guide",
	"e7125493-febc-4e8e-abdc-5fc4f94a281c": "Kumena, Tyrant of Orazca",
}

var f275SableList = map[string]string{
	"94fac5fe-97d5-4c12-a80c-8efff9d853ae": "Blood Moon",
	"5ec9f317-887a-4e08-a165-e7cf15eb071d": "Enraging Licid",
	"ed7bdb3e-5c51-4547-9266-76a791e0b2b0": "Humility",
	"d0d7250b-70d2-43f9-ae15-837227061ccb": "Life and Limb",
	"59489b46-9d02-4f3c-bcd0-884e7605e9a5": "Opalescence",
	"8dd5f5af-d2d8-4356-8617-8381081b930c": "Yavimaya, Cradle of Growth",
}

type f275Pool struct{ cards []game.Card }

func (p f275Pool) CatalogCardFacts() []game.CatalogCardFacts {
	var out []game.CatalogCardFacts
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p f275Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func f275Install(t *testing.T, lists ...map[string]string) {
	t.Helper()
	var cards []game.Card
	for _, l := range lists {
		for id, name := range l {
			cards = append(cards, game.Card{Name: name, OracleID: id, TypeLine: "Creature — Merfolk", Power: 1, Toughness: 1})
		}
	}
	prev := game.CatalogCardPool
	game.CatalogCardPool = f275Pool{cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func f275Tokens(g *game.Game, who uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == who {
			out = append(out, c)
		}
	}
	return out
}

func TestF275CardsAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, f275Scholar, "The Scholar of Seas")
	effectstest.StdRegisteredFull(t, f275Sable, "The Wise Sable")
	_ = effects.Lookup
}

func TestF275EntersMakesATokenCopyOfOneListedCard(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, typeLine string
		list                   map[string]string
	}{
		{"The Scholar of Seas", f275Scholar, "Legendary Creature — Merfolk Advisor", f275ScholarList},
		{"The Wise Sable", f275Sable, "Legendary Creature — Elder Sable Judge", f275SableList},
	} {
		seen := map[string]bool{}
		for i := 0; i < 12; i++ {
			f275Install(t, f275ScholarList, f275SableList)
			g := effectstest.NewCatalogGame(t)
			effectstest.CastCatalogSpell(t, g, tc.name, tc.typeLine, tc.oracle, nil)
			effectstest.MonSettle(t, g)
			toks := f275Tokens(g, g.Seats[0].ID)
			if len(toks) != 1 {
				t.Fatalf("%s: %d tokens, want 1", tc.name, len(toks))
			}
			found := false
			for _, n := range tc.list {
				found = found || n == toks[0].Name
			}
			if !found {
				t.Fatalf("%s: token %q is not on the list", tc.name, toks[0].Name)
			}
			seen[toks[0].Name] = true
		}
		if len(seen) < 2 {
			t.Errorf("%s: the same card every time over 12 games: %v", tc.name, seen)
		}
	}
}

func TestF275NoPoolMakesNothing(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	effectstest.CastCatalogSpell(t, g, "The Wise Sable", "Legendary Creature — Elder Sable Judge", f275Sable, nil)
	effectstest.MonSettle(t, g)
	if n := len(f275Tokens(g, g.Seats[0].ID)); n != 0 {
		t.Errorf("%d tokens with no pool", n)
	}
}

func TestF275ScholarOtherMerfolkGetPlusOne(t *testing.T) {
	// No pool: the random token (which could itself be a lord) is not made.
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	mine := effectstest.B12Creature(g, g.Seats[0].ID, "Merfolk A", "Creature — Merfolk", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Merfolk B", "Creature — Merfolk", 2, 2)
	scholar := effectstest.CastCatalogSpell(t, g, "The Scholar of Seas", "Legendary Creature — Merfolk Advisor", f275Scholar, nil)
	effectstest.MonSettle(t, g)
	if p := effects.B31CurrentPowerOf(g, mine); p != 3 {
		t.Errorf("my other Merfolk power = %d, want 3", p)
	}
	if p := effects.B31CurrentPowerOf(g, theirs); p != 2 {
		t.Errorf("their Merfolk power = %d, want 2", p)
	}
	if p := effects.B31CurrentPowerOf(g, scholar); p != 0 {
		t.Errorf("Scholar boosted itself: power %d (harness base 0)", p)
	}
}
