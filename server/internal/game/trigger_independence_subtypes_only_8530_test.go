package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_independence_subtypes_only_8530_test.go — #8530: a static that
// only adds subtypes (Dryad of the Ilysian Grove's basic land types) can't
// make an entering Clue, Treasure or Saproling a land or a creature, so a
// land or creature entry filter is still read; a subtype filter still
// counts it, since a land token can get "Forest" from it.
func TestASubtypesOnlyStaticKeepsCardTypeFiltersButNotSubtypeOnes(t *testing.T) {
	me := uuid.New()
	tok := func(typeLine string) footprintEntry {
		return footprintEntry{controller: me, nonland: true, typeLine: typeLine}
	}
	clue := batchEntries{entries: []footprintEntry{tok("Token Artifact — Clue")}}
	squirrel := batchEntries{entries: []footprintEntry{tok("Token Creature — Squirrel")}}
	none, subtypes, types := boardTypeChange{}, boardTypeChange{subtypes: true, openSubtypes: true}, boardTypeChange{cardTypes: true}
	// #10321: Gourmand's Talent's Foods and Earl of Squirrel's Squirrels.
	food := boardTypeChange{subtypes: true, adds: []string{"Food"}}
	squirrels := boardTypeChange{subtypes: true, adds: []string{"Squirrel"}}
	land := EntryWatch{Land: true, YourControl: true}
	creature := EntryWatch{Creature: true}
	forest := EntryWatch{Subtypes: []string{"Forest"}}
	rat := EntryWatch{Subtypes: []string{"Rat"}}
	for _, c := range []struct {
		name string
		b    batchEntries
		w    EntryWatch
		tc   boardTypeChange
		want bool
	}{
		{"a Clue, land filter, plain board", clue, land, none, false},
		{"a Clue, land filter, Dryad", clue, land, subtypes, false},
		{"a Clue, land filter, Life and Limb", clue, land, types, true},
		{"a Clue, creature filter, Dryad", clue, creature, subtypes, false},
		{"a Clue, creature filter, Life and Limb", clue, creature, types, true},
		{"a Clue, Forest filter, Dryad", clue, forest, subtypes, true},
		{"a Squirrel, Rat filter, plain board", squirrel, rat, none, false},
		{"a Squirrel, Rat filter, Dryad", squirrel, rat, subtypes, true},
		{"a Squirrel, creature filter, Dryad", squirrel, creature, subtypes, true},
		{"a Clue, land filter, Gourmand's Talent", clue, land, food, false},
		{"a Clue, creature filter, Gourmand's Talent", clue, creature, food, false},
		{"a Clue, Rat filter, Gourmand's Talent", clue, rat, food, false},
		{"a Clue, Food filter, Gourmand's Talent", clue, EntryWatch{Subtypes: []string{"Food"}}, food, true},
		{"a Clue, Rat filter, Earl of Squirrel", clue, rat, squirrels, false},
		{"a Clue, Squirrel filter, Earl of Squirrel", clue, EntryWatch{Subtypes: []string{"Rat", "Squirrel"}}, squirrels, true},
	} {
		if got := c.b.mayMatch(me, c.w, c.tc, false, false); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
