package game

import (
	"testing"

	"github.com/google/uuid"
)

// all_card_names_test.go — S82 GAP11 seam S11-14: an object that "has all
// card names" (Omnipresent Impostor). CR 201.2a: two objects have the same
// name if they have at least one name in common; CR 201.2b: a group has
// different names only if each has a name and no two share one.

const testAllCardNamesOracle = "test-s11-14-all-card-names"

// withAllCardNames wires a card database that knows three card names and a
// static giving the test card all card names in layer 3.
func withAllCardNames(t *testing.T) {
	t.Helper()
	prevNames := CardNameInReference
	t.Cleanup(func() { CardNameInReference = prevNames })
	CardNameInReference = func(name string) bool {
		return name == "Grizzly Bears" || name == "Llanowar Elves" || name == "Krenko, Mob Boss"
	}
	prev := CatalogStaticAbilities
	t.Cleanup(func() { CatalogStaticAbilities = prev })
	CatalogStaticAbilities = func(key string) []StaticAbility {
		if key == testAllCardNamesOracle {
			return []StaticAbility{{
				Layer:     Layer3Text,
				AppliesTo: func(target *Card, _ *Game, source *Card) bool { return target.InstanceID == source.InstanceID },
				Apply:     func(c *Characteristic, _ *Card, _ *Game, _ *Card) { c.AllCardNames = true },
			}}
		}
		if prev == nil {
			return nil
		}
		return prev(key)
	}
}

func pushAllCardNames(g *Game, controller uuid.UUID, name, typeLine string) uuid.UUID {
	c := NewCard(name, controller)
	c.TypeLine = typeLine
	c.Power, c.Toughness = 2, 1
	c.OracleID = testAllCardNamesOracle
	g.Battlefield.PushTop(c)
	g.layerVersion.Add(1)
	g.RecomputeLayersIfStaleLocked()
	return c.InstanceID
}

func TestAllCardNamesReaders(t *testing.T) {
	withAllCardNames(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var imp, bears, elves, soldier uuid.UUID
	g.WithWriteLock(func() {
		imp = pushAllCardNames(g, me.ID, "Omnipresent Impostor", "Creature — Shapeshifter")
		bears = pushNamed(g, me.ID, "Grizzly Bears", "Creature — Bear", false)
		elves = pushNamed(g, me.ID, "Llanowar Elves", "Creature — Elf", false)
		soldier = pushNamed(g, me.ID, "Soldier", "Token Creature — Soldier", false)
	})
	var i, b, e, s Card
	g.ReadSnapshot(func() {
		i, b, e, s = *findBattlefieldCard(g, imp), *findBattlefieldCard(g, bears), *findBattlefieldCard(g, elves), *findBattlefieldCard(g, soldier)
	})
	if !HasAllCardNames(i) {
		t.Fatal("the static did not give all card names")
	}
	for _, n := range []string{"Grizzly Bears", "Krenko, Mob Boss", "Omnipresent Impostor"} {
		if !PermanentHasName(i, n) || !CardNameMatches(i, n) || !HasName(i, n) {
			t.Errorf("no name %q", n)
		}
	}
	if PermanentHasName(i, "Soldier") || NamesShared(i, s) {
		t.Error("it has a name that is no card's (a token's)")
	}
	if !NamesShared(i, b) || !NamesShared(e, i) {
		t.Error("it shares no name with a card-named creature (CR 201.2a)")
	}
	if NamesShared(b, e) {
		t.Error("Grizzly Bears and Llanowar Elves share a name")
	}
	if !NamesAllDiffer([]Card{b, e, s}) || NamesAllDiffer([]Card{b, e, i}) {
		t.Error("NamesAllDiffer misreads the Impostor (CR 201.2b)")
	}
	if CardNamesDiffer([]Card{b, i}) {
		t.Error("an outside pick's different names admit the Impostor beside Grizzly Bears")
	}
	if n := DifferentNameCount([]Card{b, e, i}); n != 2 {
		t.Errorf("different names among Bears, Elves, Impostor = %d, want 2", n)
	}
	if n := DifferentNameCount([]Card{i, s}); n != 2 {
		t.Errorf("different names among Impostor and a Soldier token = %d, want 2", n)
	}
	if n := DifferentNameCount([]Card{i}); n != 1 {
		t.Errorf("different names of the Impostor alone = %d, want 1", n)
	}
	if !DiscardNamesShared([]Card{b, i}) || DiscardNamesShared([]Card{b, e, i}) {
		t.Error("DiscardNamesShared misreads the Impostor")
	}
}

// TestAllCardNamesLegendRule: a legendary permanent with all card names
// shares a name with each other legendary permanent its controller has
// whose name is a card name (CR 201.2a, 704.5j).
func TestAllCardNamesLegendRule(t *testing.T) {
	withAllCardNames(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var imp, krenko uuid.UUID
	var groups map[uuid.UUID][]uuid.UUID
	g.WithWriteLock(func() {
		imp = pushAllCardNames(g, me.ID, "Impostor Legend", "Legendary Creature — Shapeshifter")
		krenko = pushNamed(g, me.ID, "Krenko, Mob Boss", "Legendary Creature — Goblin", false)
		groups = g.legendRuleChoicesLocked()
	})
	got := groups[me.ID]
	if len(got) != 2 || !s1114ContainsID(got, imp) || !s1114ContainsID(got, krenko) {
		t.Errorf("legend rule group = %v, want the Impostor legend and Krenko", got)
	}
}

func s1114ContainsID(ids []uuid.UUID, id uuid.UUID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
