package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// search_name_slots_test.go — #5458: a library search whose picks are
// limited by a multiset of names, one card per named permanent sharing its
// name (CR 701.23a, CR 201.2a). Doubling Chant, Clarion Ultimatum.

func snsLibrary(p *Player, names ...string) []uuid.UUID {
	var ids []uuid.UUID
	for _, n := range names {
		c := Card{InstanceID: uuid.New(), Name: n, TypeLine: "Creature — Test", Owner: p.ID, Controller: p.ID}
		p.Library.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	return ids
}

func snsSearch(t *testing.T, g *Game, p *Player, slots [][]string) *PendingChoice {
	t.Helper()
	union := NameSlotsUnion(slots)
	g.WithWriteLock(func() {
		if err := g.SearchLibraryThenForEffect(SearchLibrarySpec{
			Player: p.ID,
			Pred: func(c Card) bool {
				for _, n := range NamesOf(c) {
					if union[n] {
						return true
					}
				}
				return false
			},
			Dest:    ZoneBattlefield,
			Limit:   len(slots),
			UpTo:    true,
			Shuffle: true,
			Rule:    SearchRuleSameNameAsEach(slots),
			Reason:  "a card with the same name as each",
		}); err != nil {
			t.Fatalf("search: %v", err)
		}
	})
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceSearchLibrary {
			return c
		}
	}
	t.Fatal("no search prompt")
	return nil
}

func snsLegal(g *Game, c *PendingChoice, picks ...uuid.UUID) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.SearchPickLegalLocked(c, picks)
}

// TestNameSlotsAllowOneCardPerNamedPermanent is the positive case and the
// refusal: two Bear slots take two Bears; one Bear slot takes one.
func TestNameSlotsAllowOneCardPerNamedPermanent(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := snsLibrary(me, "Bear", "Bear", "Elf", "Bear")
	c := snsSearch(t, g, me, [][]string{{"Bear"}, {"Bear"}, {"Elf"}})
	if !snsLegal(g, c, ids[0], ids[1], ids[2]) {
		t.Error("two Bears and an Elf for two Bear slots and an Elf slot were refused")
	}
	if snsLegal(g, c, ids[0], ids[1], ids[3]) {
		t.Error("three Bears for two Bear slots were accepted")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{ids[0], ids[1], ids[3]}); err == nil {
		t.Fatal("the resolver took three Bears for two slots")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{ids[0], ids[2]}); err != nil {
		t.Fatalf("a Bear and an Elf: %v", err)
	}
	if !g.Battlefield.Contains(ids[0]) || !g.Battlefield.Contains(ids[2]) {
		t.Error("the found cards are not on the battlefield")
	}
}

// TestNameSlotsMatchAnyNameOfASlot: a slot with two names (CR 201.2a) takes
// a card with either, and the assignment is a matching, not first-fit.
func TestNameSlotsMatchAnyNameOfASlot(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := snsLibrary(me, "Fire", "Ice")
	c := snsSearch(t, g, me, [][]string{{"Fire", "Ice"}, {"Fire"}})
	// Ice can only go to the first slot, so Fire must take the second.
	if !snsLegal(g, c, ids[1], ids[0]) {
		t.Error("Ice and Fire for {Fire, Ice} and {Fire} were refused")
	}
}

// TestNameSlotsSurviveASnapshotRoundTrip: the slots are data on the prompt,
// and a restored table enforces them.
func TestNameSlotsSurviveASnapshotRoundTrip(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	ids := snsLibrary(me, "Bear", "Bear")
	c := snsSearch(t, g, me, [][]string{{"Bear"}})
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var back GameSnapshot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	r, err := back.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := r.ResolveSearchLibrary(c.ID, me.ID, ids); err == nil {
		t.Fatal("the restored search took two Bears for one slot")
	}
	if err := r.ResolveSearchLibrary(c.ID, me.ID, ids[:1]); err != nil {
		t.Fatalf("one Bear after restore: %v", err)
	}
}
