package game

import (
	"testing"

	"github.com/google/uuid"
)

// random_catalog_card_test.go — S7-17 (#6479): "conjure a random <quality>
// card" draws from the catalog pool, by the filter, from the keyed pick
// stream, and lands through conjure's own doors.

type fakeCatalogPool struct{ cards []Card }

func (f fakeCatalogPool) CatalogCardFacts() []CatalogCardFacts {
	out := make([]CatalogCardFacts, 0, len(f.cards))
	for _, c := range f.cards {
		out = append(out, FactsOfCatalogCard(c))
	}
	return out
}

func (f fakeCatalogPool) CatalogCardTemplate(oracleID string) (Card, bool) {
	for _, c := range f.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return Card{}, false
}

func withCatalogPool(t *testing.T, cards ...Card) {
	t.Helper()
	prev := CatalogCardPool
	CatalogCardPool = fakeCatalogPool{cards: cards}
	t.Cleanup(func() { CatalogCardPool = prev })
}

func poolCard(name, typeLine, cost string) Card {
	c := collectionCard(name, typeLine)
	c.ManaCost = cost
	return c
}

func TestCatalogCardFilterReadsTypeSubtypeLandAndManaValue(t *testing.T) {
	bears := FactsOfCatalogCard(poolCard("Grizzly Bears", "Creature — Bear", "{1}{G}"))
	shrine := FactsOfCatalogCard(poolCard("Honden of Life's Web", "Legendary Enchantment — Shrine", "{4}{G}"))
	land := FactsOfCatalogCard(poolCard("Dryad Arbor", "Land Creature — Forest Dryad", ""))
	sliver := FactsOfCatalogCard(poolCard("Muscle Sliver", "Creature — Sliver", "{G}"))
	shifter := FactsOfCatalogCard(poolCard("Mistform Sliver", "Creature — Shapeshifter Sliver", "{2}{U}"))
	cases := []struct {
		name string
		f    CatalogCardFilter
		c    CatalogCardFacts
		want bool
	}{
		{"creature MV 2", CatalogCardFilter{CardType: "creature", ManaValue: 2, HasManaValue: true}, bears, true},
		{"creature MV 3", CatalogCardFilter{CardType: "creature", ManaValue: 3, HasManaValue: true}, bears, false},
		{"artifact", CatalogCardFilter{CardType: "artifact"}, bears, false},
		{"Shrine", CatalogCardFilter{Subtype: "Shrine"}, shrine, true},
		{"Shrine is not a Bear", CatalogCardFilter{Subtype: "Shrine"}, bears, false},
		{"nonland creature", CatalogCardFilter{CardType: "creature", NonLand: true}, land, false},
		{"creature MV 0", CatalogCardFilter{CardType: "creature", ManaValue: 0, HasManaValue: true}, land, true},
		// Sliver Queen Avatar's "non-Shapeshifter Sliver" and Stonehewer Giant
		// Avatar's "mana value less than".
		{"Sliver", CatalogCardFilter{Subtype: "Sliver", NotSubtype: "Shapeshifter"}, sliver, true},
		{"Shapeshifter Sliver", CatalogCardFilter{Subtype: "Sliver", NotSubtype: "Shapeshifter"}, shifter, false},
		{"not a Shapeshifter", CatalogCardFilter{NotSubtype: "Shapeshifter"}, bears, true},
		{"MV 2 is less than 3", CatalogCardFilter{LessThanManaValue: 3, HasLessThanManaValue: true}, bears, true},
		{"MV 2 is not less than 2", CatalogCardFilter{LessThanManaValue: 2, HasLessThanManaValue: true}, bears, false},
		{"nothing is less than 0", CatalogCardFilter{LessThanManaValue: 0, HasLessThanManaValue: true}, land, false},
		// "an instant or sorcery card" (S82 GAP8 g012).
		{"instant or sorcery: a creature", CatalogCardFilter{AnyCardType: []string{"instant", "sorcery"}}, bears, false},
		{"instant or sorcery: a sorcery", CatalogCardFilter{AnyCardType: []string{"instant", "sorcery"}}, CatalogCardFacts{TypeLine: "Kindred Sorcery — Elemental"}, true},
	}
	for _, tc := range cases {
		if got := tc.f.Matches(tc.c); got != tc.want {
			t.Errorf("%s: Matches = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// With no pool, or no card of the quality, nothing is conjured and the tail
// still runs; otherwise the one card matching lands where the spec says,
// conjured and owned by the player, with the template's oracle ID.
func TestConjureRandomCatalogCardLandsOneMatchingCard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	spec := ConjureSpec{Player: me.ID, Zone: ZoneHand}
	creature2 := CatalogCardFilter{CardType: "creature", ManaValue: 2, HasManaValue: true}
	var ids []uuid.UUID
	var err error
	hand := me.Hand.Size()
	g.WithWriteLock(func() { ids, err = g.ConjureRandomCatalogCardForEffect(spec, creature2) })
	if err != nil || len(ids) != 0 || me.Hand.Size() != hand {
		t.Fatalf("no pool: ids %v err %v, hand %d→%d", ids, err, hand, me.Hand.Size())
	}

	withCatalogPool(t,
		poolCard("Grizzly Bears", "Creature — Bear", "{1}{G}"),
		poolCard("Gray Ogre", "Creature — Ogre", "{2}{R}"),
		poolCard("Shock", "Instant", "{R}"),
	)
	g.WithWriteLock(func() {
		ids, err = g.ConjureRandomCatalogCardForEffect(spec, CatalogCardFilter{CardType: "creature", ManaValue: 7, HasManaValue: true})
	})
	if err != nil || len(ids) != 0 {
		t.Fatalf("no MV 7 creature: ids %v err %v", ids, err)
	}
	g.WithWriteLock(func() { ids, err = g.ConjureRandomCatalogCardForEffect(spec, creature2) })
	if err != nil || len(ids) != 1 {
		t.Fatalf("conjure: ids %v err %v", ids, err)
	}
	c := g.findCardByIDLocked(ids[0])
	if c == nil || !me.Hand.Contains(ids[0]) || c.Name != "Grizzly Bears" || !c.Conjured || c.Owner != me.ID || c.OracleID != "oracle-Grizzly Bears" {
		t.Fatalf("hand card %+v, want a conjured Grizzly Bears owned by me in my hand", c)
	}

	// Onto the battlefield, through the entry pipeline.
	g.WithWriteLock(func() {
		ids, err = g.ConjureRandomCatalogCardForEffect(ConjureSpec{Player: me.ID, Zone: ZoneBattlefield, Tapped: true},
			CatalogCardFilter{CardType: "creature", ManaValue: 3, HasManaValue: true})
	})
	if err != nil || len(ids) != 1 {
		t.Fatalf("battlefield conjure: ids %v err %v", ids, err)
	}
	perm := g.findCardByIDLocked(ids[0])
	if perm == nil || !g.Battlefield.Contains(ids[0]) || perm.Name != "Gray Ogre" || !perm.Tapped || perm.Controller != me.ID {
		t.Fatalf("battlefield card %+v, want a tapped Gray Ogre I control", perm)
	}
	// Into exile (S82 GAP8 g012): the shared exile zone, face up.
	g.WithWriteLock(func() {
		ids, err = g.ConjureRandomCatalogCardForEffect(ConjureSpec{Player: me.ID, Zone: ZoneExile}, CatalogCardFilter{CardType: "instant"})
	})
	if err != nil || len(ids) != 1 {
		t.Fatalf("exile conjure: ids %v err %v", ids, err)
	}
	ex := g.findCardByIDLocked(ids[0])
	if ex == nil || !g.Exile.Contains(ids[0]) || ex.Name != "Shock" || !ex.Conjured || ex.Owner != me.ID || !ex.IsKnownTo(g.Seats[1].ID) {
		t.Fatalf("exiled card %+v, want a conjured Shock I own, face up in exile", ex)
	}
	g.WithWriteLock(func() {
		ids, err = g.ConjureRandomCatalogCardForEffect(ConjureSpec{Player: me.ID, Zone: ZoneExile, TokenCard: true}, CatalogCardFilter{CardType: "instant"})
	})
	if err == nil {
		t.Error("a token card was conjured into exile")
	}
}

// The pick is spread over every matching card.
func TestRandomCatalogCardPicksAcrossThePool(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCatalogPool(t,
		poolCard("Grizzly Bears", "Creature — Bear", "{1}{G}"),
		poolCard("Elvish Visionary", "Creature — Elf Shaman", "{1}{G}"),
		poolCard("Gray Ogre", "Creature — Ogre", "{2}{R}"),
	)
	seen := map[string]bool{}
	for range 30 {
		var c Card
		var ok bool
		g.WithWriteLock(func() {
			c, ok = g.RandomCatalogCardForEffect(RandomDraw{Player: me.ID}, CatalogCardFilter{CardType: "creature", ManaValue: 2, HasManaValue: true})
		})
		if !ok || c.Name == "Gray Ogre" {
			t.Fatalf("picked %q ok=%v", c.Name, ok)
		}
		seen[c.Name] = true
	}
	if len(seen) != 2 {
		t.Errorf("thirty picks chose only %v", seen)
	}
}
