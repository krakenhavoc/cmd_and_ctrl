package game

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// creature_card_name_test.go — #6097: a card-name prompt that asks for a
// creature card name checks the answer against the card database, stores
// the database's spelling, survives a snapshot, and falls back to the
// shape check in a bare engine.

type fakeCreatureNames []string

func (f fakeCreatureNames) CreatureCardName(name string) (string, bool) {
	for _, n := range f {
		if strings.EqualFold(n, strings.TrimSpace(name)) {
			return n, true
		}
	}
	return "", false
}

func (f fakeCreatureNames) SearchCreatureCardNames(q string, limit int) []string {
	var out []string
	for _, n := range f {
		if strings.Contains(strings.ToLower(n), strings.ToLower(q)) && len(out) < limit {
			out = append(out, n)
		}
	}
	return out
}

func queueCreatureName(t *testing.T, g *Game, owner *Player) (uuid.UUID, uuid.UUID) {
	t.Helper()
	src := pushGateCard(g, "Psychic Paper", "Artifact — Equipment", "", owner.ID)
	var choice uuid.UUID
	g.WithWriteLock(func() {
		choice = g.QueueCardNamePromptForEffect(CardNamePrompt{
			Chooser: owner.ID, Source: src, Reason: "Psychic Paper", CreatureCardName: true,
		})
	})
	if choice == uuid.Nil {
		t.Fatal("QueueCardNamePromptForEffect queued nothing")
	}
	return src, choice
}

func TestACreatureCardNameIsCheckedAgainstTheDatabase(t *testing.T) {
	prev := CreatureCardNames
	CreatureCardNames = fakeCreatureNames{"Grizzly Bears", "Serra Angel"}
	t.Cleanup(func() { CreatureCardNames = prev })

	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src, choice := queueCreatureName(t, g, me)

	// The prompt survives a snapshot round trip with its vocabulary.
	_, restored := roundTrip(t, g)
	var kept bool
	restored.ReadSnapshot(func() {
		for _, c := range restored.PendingChoices {
			if c != nil && c.ID == choice {
				kept = c.CreatureCardName
			}
		}
	})
	if !kept {
		t.Error("the restored prompt no longer asks for a creature card name")
	}

	for _, bad := range []string{"Lightning Bolt", "Grizzly", ""} {
		if err := g.ResolveCardNameChoice(choice, me.ID, bad); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("%q: err = %v, want ErrInvalidParam", bad, err)
		}
	}
	// Only the chooser may search, and only an open prompt.
	if _, err := g.SearchCreatureCardNames(choice, opp.ID, "bear", 0); !errors.Is(err, ErrNotACreatureCardNamePick) {
		t.Errorf("an opponent searched: err = %v", err)
	}
	if got, err := g.SearchCreatureCardNames(choice, me.ID, "bear", 0); err != nil || len(got) != 1 || got[0] != "Grizzly Bears" {
		t.Errorf("search = %v, %v; want [Grizzly Bears]", got, err)
	}

	if err := g.ResolveCardNameChoice(choice, me.ID, "  serra ANGEL "); err != nil {
		t.Fatalf("a creature card's name was refused: %v", err)
	}
	var got string
	g.ReadSnapshot(func() { got = g.ChosenNameOf(src) })
	if got != "Serra Angel" {
		t.Errorf("ChosenName = %q, want the database's spelling", got)
	}
	if _, err := g.SearchCreatureCardNames(choice, me.ID, "bear", 0); !errors.Is(err, ErrNotACreatureCardNamePick) {
		t.Errorf("an answered prompt was searched: err = %v", err)
	}
}

func TestACreatureCardNameWithNoDatabaseIsCheckedOnlyForShape(t *testing.T) {
	prev := CreatureCardNames
	CreatureCardNames = nil
	t.Cleanup(func() { CreatureCardNames = prev })

	g := newActiveGame(t)
	me := g.Seats[0]
	src, choice := queueCreatureName(t, g, me)
	if err := g.ResolveCardNameChoice(choice, me.ID, " Grizzly Bears "); err != nil {
		t.Fatalf("ResolveCardNameChoice: %v", err)
	}
	var got string
	g.ReadSnapshot(func() { got = g.ChosenNameOf(src) })
	if got != "Grizzly Bears" {
		t.Errorf("ChosenName = %q, want the trimmed answer", got)
	}
}

func TestCardNameChoiceAccepts(t *testing.T) {
	prev := CreatureCardNames
	CreatureCardNames = fakeCreatureNames{"Grizzly Bears"}
	t.Cleanup(func() { CreatureCardNames = prev })

	creature := &PendingChoice{Kind: PendingChoiceCardName, CreatureCardName: true}
	notBasic := &PendingChoice{Kind: PendingChoiceCardName, NotBasicLandName: true}
	plain := &PendingChoice{Kind: PendingChoiceCardName}
	for _, tc := range []struct {
		c    *PendingChoice
		name string
		want bool
	}{
		{creature, "grizzly bears", true},
		{creature, "Sol Ring", false},
		{notBasic, "Forest", false},
		{notBasic, "Sol Ring", true},
		{plain, "Anything At All", true},
		{plain, "  ", false},
	} {
		if got := CardNameChoiceAccepts(tc.c, tc.name); got != tc.want {
			t.Errorf("CardNameChoiceAccepts(creature=%v, notBasic=%v, %q) = %v, want %v",
				tc.c.CreatureCardName, tc.c.NotBasicLandName, tc.name, got, tc.want)
		}
	}
}
