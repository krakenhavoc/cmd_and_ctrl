package decklibrary

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

// Tests for SaveBeside (#8953): a deck seated at a table never replaces a
// different saved deck.

func TestSaveBesideKeepsBothAndReusesTheSameDeck(t *testing.T) {
	ctx := context.Background()
	s, d := openStore(t)
	owner, other := mustUser(t, d, "Alice"), mustUser(t, d, "Bob")
	const link = "https://moxfield.com/decks/abc"

	if _, err := s.Upsert(ctx, other, "Kenrith", "text", "someone else's", nil, 100); err != nil {
		t.Fatal(err)
	}
	for i, step := range []struct {
		text, url string
		name      string
		created   bool
		wantURL   string
	}{
		{"list A", "", "Kenrith", true, ""},
		{"list B", "", "Kenrith (2)", true, ""},
		{"list C", link, "Kenrith (3)", true, link},
		{"list A", "", "Kenrith", false, ""},
		{"list B", "", "Kenrith (2)", false, ""},
		// The deck behind a link changed: the same deck, updated.
		{"list C, updated", link, "Kenrith (3)", false, link},
		// Pasting what the link gave keeps the link.
		{"list C, updated", "", "Kenrith (3)", false, link},
	} {
		got, created, err := s.SaveBeside(ctx, owner, "Kenrith", "text", step.text, step.url, nil, 100)
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if got.Name != step.name || created != step.created || got.SourceText != step.text || got.SourceURL != step.wantURL {
			t.Errorf("step %d: saved %q (created %v, link %q, list %q), want %q (created %v, link %q)",
				i, got.Name, created, got.SourceURL, got.SourceText, step.name, step.created, step.wantURL)
		}
	}
	if n, _ := s.Count(ctx, owner); n != 3 {
		t.Errorf("%d decks, want 3", n)
	}
}

func TestSaveBesideFillsAGapAndStillFindsTheDecksPastIt(t *testing.T) {
	ctx := context.Background()
	s, d := openStore(t)
	owner := mustUser(t, d, "Alice")
	for _, text := range []string{"A", "B", "C"} {
		if _, _, err := s.SaveBeside(ctx, owner, "Kenrith", "text", text, "", nil, 100); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := s.List(ctx, owner)
	for _, deck := range list {
		if deck.Name == "Kenrith (2)" {
			if err := s.Delete(ctx, owner, deck.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got, created, err := s.SaveBeside(ctx, owner, "Kenrith", "text", "C", "", nil, 100); err != nil || created || got.Name != "Kenrith (3)" {
		t.Errorf("list C again = %q (created %v), %v; want Kenrith (3) reused", got.Name, created, err)
	}
	if got, created, err := s.SaveBeside(ctx, owner, "Kenrith", "text", "D", "", nil, 100); err != nil || !created || got.Name != "Kenrith (2)" {
		t.Errorf("list D = %q (created %v), %v; want a new Kenrith (2)", got.Name, created, err)
	}
}

func TestSaveBesideAtTheCap(t *testing.T) {
	ctx := context.Background()
	s, d := openStore(t)
	owner := mustUser(t, d, "Alice")
	for i := range MaxDecks {
		if _, err := s.Upsert(ctx, owner, fmt.Sprintf("Deck %d", i), "text", "A", nil, 100); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.SaveBeside(ctx, owner, "Deck 7", "text", "B", "", nil, 100); !errors.Is(err, ErrLibraryFull) {
		t.Errorf("a different list at the cap = %v, want ErrLibraryFull", err)
	}
	if got, _ := s.List(ctx, owner); len(got) != MaxDecks {
		t.Errorf("%d decks", len(got))
	}
	if _, created, err := s.SaveBeside(ctx, owner, "Deck 7", "text", "A", "", nil, 100); err != nil || created {
		t.Errorf("the same deck at the cap = created %v, %v; want it updated", created, err)
	}
}
