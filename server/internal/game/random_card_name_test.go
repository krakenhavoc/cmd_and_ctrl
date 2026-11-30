package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// random_card_name_test.go — the random nonland card name and the copy cast
// from it (Discord, Lord of Disharmony; ADR 0099's 2026-11-30 amendment).
//
//	201.4  If an effect instructs a player to choose a card name, the player
//	       must choose the name of a card in the Oracle card reference.
//	707.13 … the player uses the Oracle card reference to determine the
//	       characteristics of the copy and creates the copy outside of the
//	       game.

func withNamePool(t *testing.T, names ...string) {
	t.Helper()
	prev := CatalogNonlandCardNames
	CatalogNonlandCardNames = func() []string { return names }
	t.Cleanup(func() { CatalogNonlandCardNames = prev })
}

// The name comes from the pool, from the seeded pick stream; no pool, no
// name.
func TestARandomNameComesFromThePool(t *testing.T) {
	g := newActiveGame(t)
	var name string
	g.WithWriteLock(func() { name = g.ChooseRandomCatalogNonlandNameForEffect() })
	if name != "" {
		t.Fatalf("an empty pool chose %q", name)
	}
	withNamePool(t, "Alpha", "Beta", "Gamma")
	seen := map[string]bool{}
	for range 30 {
		g.WithWriteLock(func() { name = g.ChooseRandomCatalogNonlandNameForEffect() })
		if name != "Alpha" && name != "Beta" && name != "Gamma" {
			t.Fatalf("chose %q, not in the pool", name)
		}
		seen[name] = true
	}
	if len(seen) < 2 {
		t.Errorf("thirty picks chose only %v", seen)
	}
}

// The copy is made outside the game from the database's record, may be cast
// for its own cost with mana of any type, and is gone after the player's
// next end step if not cast (CR 704.5e).
func TestARandomNameCopyIsCastWithManaOfAnyTypeUntilYourNextEndStep(t *testing.T) {
	bear := collectionCard("Grizzly Bears", "Creature — Bear")
	bear.ManaCost = "{1}{G}"
	withCollection(t, bear)
	g := newActiveGame(t)
	me := g.Seats[0]
	advanceTo(t, g, StepPrecombatMain)
	var id uuid.UUID
	var err error
	g.WithWriteLock(func() {
		id, err = g.CopyNamedFromCollectionUntilYourNextEndStepForEffect(RandomNameCopyOffer{Player: me.ID, SourceName: "Test"}, "Grizzly Bears")
	})
	if err != nil {
		t.Fatalf("copy: %v", err)
	}
	if !me.Sideboard.Contains(id) {
		t.Fatal("the copy is not outside the game with its owner")
	}
	// Two colourless mana pay {1}{G}: mana of any type.
	me.ManaPool.AddMana(ManaToken{Color: "C"}, ManaToken{Color: "C"})
	if err := castFromOutsideStrict(g, me, id); err != nil {
		t.Fatalf("cast the copy with colourless mana: %v", err)
	}
}

func TestARandomNameCopyNotCastIsGoneAfterYourNextEndStep(t *testing.T) {
	bear := collectionCard("Grizzly Bears", "Creature — Bear")
	bear.ManaCost = "{1}{G}"
	withCollection(t, bear)
	g := newActiveGame(t)
	me := g.Seats[0]
	advanceToStepOfSeat(t, g, 0, StepEnd)
	var id uuid.UUID
	g.WithWriteLock(func() {
		id, _ = g.CopyNamedFromCollectionUntilYourNextEndStepForEffect(RandomNameCopyOffer{Player: me.ID, SourceName: "Test"}, "Grizzly Bears")
	})
	// Made in this end step: it lasts through the opponent's turn and into
	// my next turn.
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	if !me.Sideboard.Contains(id) {
		t.Fatal("the copy was gone before the next end step")
	}
	advanceToStepOfSeat(t, g, 1, StepUpkeep)
	if me.Sideboard.Contains(id) {
		t.Error("the copy outlived the next end step (CR 704.5e)")
	}
}

// A name the database does not know makes nothing.
func TestARandomNameCopyOfAnUnknownNameIsRefused(t *testing.T) {
	withCollection(t)
	g := newActiveGame(t)
	var err error
	g.WithWriteLock(func() {
		_, err = g.CopyNamedFromCollectionUntilYourNextEndStepForEffect(RandomNameCopyOffer{Player: g.Seats[0].ID}, "No Such Card")
	})
	if !errors.Is(err, ErrNotConjurable) {
		t.Errorf("err %v, want ErrNotConjurable", err)
	}
}

// A split card's half is a name of its own (CR 201.4b): the copy is cast as
// that half.
func TestARandomNameOfAHalfOpensThatHalf(t *testing.T) {
	c := Card{Name: "Fire // Ice", Faces: []Face{{Name: "Fire"}, {Name: "Ice"}}}
	if got := namedFaces(c, "Ice"); len(got) != 1 || got[0] != 1 {
		t.Errorf("faces %v, want [1]", got)
	}
	if got := namedFaces(c, "Fire // Ice"); got != nil {
		t.Errorf("the card's own name opened faces %v", got)
	}
}
