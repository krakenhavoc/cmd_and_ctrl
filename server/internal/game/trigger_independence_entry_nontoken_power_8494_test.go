package game

import (
	"testing"

	"github.com/google/uuid"
)

// #8494: EntryWatch.Nontoken and EntryWatch.MinPower. A token is never a
// nontoken permanent (CR 111.1); a token template's printed power is read
// only when it is a real number and nothing on the board could change it.
func TestEntryWatchNontokenAndMinPowerFilters(t *testing.T) {
	me := uuid.New()
	tok := func(power int, known bool) footprintEntry {
		return footprintEntry{controller: me, nonland: true, typeLine: "Token Creature — Plant", token: true, power: power, powerKnown: known}
	}
	card := footprintEntry{controller: me} // a returned card: nontoken, power unknown
	guardian := EntryWatch{Creature: true, YourControl: true, Nontoken: true}
	uprising := EntryWatch{Creature: true, YourControl: true, MinPower: 4}
	for _, c := range []struct {
		name         string
		e            footprintEntry
		w            EntryWatch
		powerChanges bool
		want         bool
	}{
		{"a token, nontoken filter", tok(0, true), guardian, false, false},
		{"a 6/6 token, nontoken filter", tok(6, true), guardian, false, false},
		{"a returned card, nontoken filter", card, guardian, false, true},
		{"a 0/1 Plant, power 4", tok(0, true), uprising, false, false},
		{"a 3/3 Golem, power 4", tok(3, true), uprising, false, false},
		{"a 4/4 token, power 4", tok(4, true), uprising, false, true},
		{"an X/X token, power 4", tok(0, false), uprising, false, true},
		{"a 3/3 Golem beside an anthem, power 4", tok(3, true), uprising, true, true},
		{"a returned card, power 4", card, uprising, false, true},
	} {
		b := batchEntries{entries: []footprintEntry{c.e}}
		if got := b.mayMatch(me, c.w, boardTypeChange{}, c.powerChanges, false); got != c.want {
			t.Errorf("%s: mayMatch = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTemplatePowerKnown(t *testing.T) {
	for _, c := range []struct {
		name string
		tmpl Card
		want bool
	}{
		{"0/1 Plant", Card{TypeLine: "Token Creature — Plant", Toughness: 1}, true},
		{"3/3 Golem", Card{TypeLine: "Token Artifact Creature — Phyrexian Golem", Power: 3, Toughness: 3}, true},
		{"0/0 untyped stats", Card{TypeLine: "Token Creature — Ooze"}, false},
		{"0/0 printed Germ", Card{TypeLine: "Token Creature — Phyrexian Germ", PrintedPTKnown: true}, true},
		{"`*` toughness", Card{TypeLine: "Token Creature — Ooze", Power: 1, VariableToughness: true}, false},
		{"with counters", Card{TypeLine: "Token Creature — Construct", Toughness: 1, Counters: map[string]int{CounterPlusOne: 2}}, false},
		{"a Treasure", Card{TypeLine: "Token Artifact — Treasure"}, false},
		{"no type line", Card{Power: 2, Toughness: 2}, false},
	} {
		if got := templatePowerKnown(c.tmpl); got != c.want {
			t.Errorf("%s: templatePowerKnown = %v, want %v", c.name, got, c.want)
		}
	}
}
