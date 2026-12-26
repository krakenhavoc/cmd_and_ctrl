package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_independence_entry_subtype_8203_test.go — #8203: an entry
// watcher that declares the subtypes it sees (EntryWatch.Subtypes) is
// answered from the entering tokens' template type lines.

func TestBatchEntriesAnswerASubtypeFilter(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	tok := func(p uuid.UUID, typeLine string) footprintEntry {
		return footprintEntry{controller: p, nonland: true, typeLine: typeLine}
	}
	squeak := EntryWatch{YourControl: true, Subtypes: []string{"Hamster", "Mouse", "Rat", "Squirrel"}}
	anyController := EntryWatch{Subtypes: []string{"Squirrel"}}
	for _, c := range []struct {
		name        string
		b           batchEntries
		w           EntryWatch
		typesChange bool
		want        bool
	}{
		{"nothing enters", batchEntries{}, squeak, false, false},
		{"my Vampire Demon", batchEntries{entries: []footprintEntry{tok(me, "Token Creature — Vampire Demon")}}, squeak, false, false},
		{"my Treasure", batchEntries{entries: []footprintEntry{tok(me, "Token Artifact — Treasure")}}, squeak, false, false},
		{"my Squirrel", batchEntries{entries: []footprintEntry{tok(me, "Token Creature — Squirrel")}}, squeak, false, true},
		{"a Rat among other tokens", batchEntries{entries: []footprintEntry{tok(me, "Token Artifact — Treasure"), tok(me, "Token Creature — Rat")}}, squeak, false, true},
		{"an opponent's Squirrel, you control", batchEntries{entries: []footprintEntry{tok(opp, "Token Creature — Squirrel")}}, squeak, false, false},
		{"an opponent's Squirrel, any controller", batchEntries{entries: []footprintEntry{tok(opp, "Token Creature — Squirrel")}}, anyController, false, true},
		{"my changeling Shapeshifter", batchEntries{entries: []footprintEntry{{controller: me, nonland: true, typeLine: "Token Creature — Shapeshifter", changeling: true}}}, squeak, false, true},
		{"my Vampire beside a type-changing static", batchEntries{entries: []footprintEntry{tok(me, "Token Creature — Vampire")}}, squeak, true, true},
		{"an entry with no type line", batchEntries{entries: []footprintEntry{{controller: me, nonland: true}}}, squeak, false, true},
		{"an entry no footprint describes", batchEntries{unknown: true}, squeak, false, true},
	} {
		if got := c.b.mayMatch(me, c.w, boardTypeChange{cardTypes: c.typesChange, subtypes: c.typesChange}, false, false); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestATokenFootprintKnowsItsTemplateTypes(t *testing.T) {
	s := FootprintTokenStep(FootprintCreateToken, 1, Card{TypeLine: "Token Creature — Vampire Demon"})
	if s.TokenTypeLine != "Token Creature — Vampire Demon" || s.TokenChangeling {
		t.Errorf("Vampire Demon: %q changeling %v", s.TokenTypeLine, s.TokenChangeling)
	}
	s = FootprintTokenStep(FootprintCreateToken, 1, Card{TypeLine: "Token Creature — Shapeshifter", Keywords: []string{"Changeling"}})
	if !s.TokenChangeling {
		t.Error("a changeling template doesn't say so")
	}
}
