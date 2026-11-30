package game

import (
	"slices"
	"testing"
)

// cast_creature_type_permanent_test.go — #5458: a creature type chosen as a
// PERMANENT spell is cast (Caller of the Hunt's additional cost, CR 601.2b)
// stays with the permanent it becomes (CR 400.7d), and only then; and the
// types offered for it include its own.

// withCastTypeCards marks the catalog keys in `keys` as choosing a creature
// type as they are cast, for the test.
func withCastTypeCards(t *testing.T, keys ...string) {
	t.Helper()
	prev := CatalogChoosesCreatureTypeAsCast
	CatalogChoosesCreatureTypeAsCast = func(key string) bool { return slices.Contains(keys, key) }
	t.Cleanup(func() { CatalogChoosesCreatureTypeAsCast = prev })
}

func TestACastTimeCreatureTypeStaysWithThePermanentTheSpellBecomes(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCastTypeCards(t, "caller-oracle")
	caller := NewCard("Caller", me.ID)
	caller.OracleID = "caller-oracle"
	caller.TypeLine = "Creature — Human"
	caller.NamedTribe = "Elf"
	other := NewCard("Plain Bear", me.ID)
	other.TypeLine = "Creature — Bear"
	other.NamedTribe = "Elf"
	g.Stack.PushTop(caller)
	g.Stack.PushTop(other)

	// CR 400.7d: the spell becomes the permanent and keeps the type.
	if _, err := MoveCard(g.Stack, g.Battlefield, caller.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c, ok := battlefieldCardByID(g, caller.InstanceID); !ok || c.NamedTribe != "Elf" {
		t.Fatalf("the permanent's chosen type is %q, want Elf", c.NamedTribe)
	}
	// CR 400.7: a card that does not choose as it is cast keeps nothing.
	if _, err := MoveCard(g.Stack, g.Battlefield, other.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c, _ := battlefieldCardByID(g, other.InstanceID); c.NamedTribe != "" {
		t.Errorf("a card with no cast-time choice kept %q", c.NamedTribe)
	}
	// Leaving the battlefield forgets it.
	if _, err := MoveCard(g.Battlefield, me.Hand, caller.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c := handCard(me, caller.InstanceID); c == nil || c.NamedTribe != "" {
		t.Errorf("the card in hand kept a chosen type")
	}
}

func TestACastTimeCreatureTypeLeavingTheStackElsewhereIsForgotten(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withCastTypeCards(t, "caller-oracle")
	caller := NewCard("Caller", me.ID)
	caller.OracleID = "caller-oracle"
	caller.TypeLine = "Creature — Human"
	caller.NamedTribe = "Elf"
	g.Stack.PushTop(caller)
	// Countered: to the graveyard, a new object (CR 400.7).
	if _, err := MoveCard(g.Stack, me.Graveyard, caller.InstanceID); err != nil {
		t.Fatal(err)
	}
	for _, c := range me.Graveyard.Cards {
		if c.InstanceID == caller.InstanceID && c.NamedTribe != "" {
			t.Errorf("the countered card kept %q", c.NamedTribe)
		}
	}
}

func TestCastCreatureTypeOptionsIncludeAPermanentSpellsOwnTypes(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	elf := NewCard("Elf", me.ID)
	elf.TypeLine = "Creature — Elf Warrior"
	g.Battlefield.PushTop(elf)
	caller := NewCard("Caller", me.ID)
	caller.TypeLine = "Creature — Human"
	sorcery := NewCard("Snare", me.ID)
	sorcery.TypeLine = "Sorcery"
	var got, gotSorcery []string
	g.WithWriteLock(func() {
		got = g.CastCreatureTypeOptionsForEffect(caller)
		gotSorcery = g.CastCreatureTypeOptionsForEffect(sorcery)
	})
	if want := []string{"Elf", "Human", "Warrior"}; !slices.Equal(got, want) {
		t.Errorf("options for a Human creature spell: %q, want %q", got, want)
	}
	if want := []string{"Elf", "Warrior"}; !slices.Equal(gotSorcery, want) {
		t.Errorf("options for a sorcery: %q, want %q", gotSorcery, want)
	}
}
