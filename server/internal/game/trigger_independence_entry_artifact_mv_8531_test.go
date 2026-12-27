package game

import (
	"testing"

	"github.com/google/uuid"
)

// #8531: EntryWatch.Artifact and EntryWatch.MinManaValue. A token's mana
// value is its template's mana cost's, zero for one with none (CR
// 202.3a), read only when nothing on the board could make it enter as a
// copy of something else (CR 707.2).
func TestEntryWatchArtifactAndMinManaValueFilters(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	tok := func(typeLine, cost string, who uuid.UUID) footprintEntry {
		s := FootprintTokenStep(FootprintCreateToken, 1, Card{TypeLine: typeLine, ManaCost: cost})
		return footprintEntry{controller: who, nonland: s.TokenNonland, typeLine: s.TokenTypeLine, token: true,
			manaValue: s.TokenManaValue, manaValueKnown: s.TokenManaValueKnown}
	}
	thopter := tok("Token Artifact Creature — Thopter", "", me)
	beast := tok("Token Creature — Beast", "", me)
	relic := tok("Token Artifact", "{3}", me)
	card := footprintEntry{controller: me} // a returned card: type and mana value unknown
	synth := EntryWatch{Artifact: true, YourControl: true, MinManaValue: 3}
	quicksmith := EntryWatch{Artifact: true, YourControl: true}
	for _, c := range []struct {
		name                      string
		e                         footprintEntry
		w                         EntryWatch
		typesChange, valueChanges bool
		want                      bool
	}{
		{"a Thopter, mana value 3", thopter, synth, false, false, false},
		{"a Thopter beside a copy effect, mana value 3", thopter, synth, false, true, true},
		{"a token costing {3}, mana value 3", relic, synth, false, false, true},
		{"a returned card, mana value 3", card, synth, false, false, true},
		{"a Thopter, an artifact", thopter, quicksmith, false, false, true},
		{"a Beast, an artifact", beast, quicksmith, false, false, false},
		{"a Beast beside a type changer, an artifact", beast, quicksmith, true, false, true},
		{"a returned card, an artifact", card, quicksmith, false, false, true},
		{"an opponent's Thopter, an artifact you control", tok("Token Artifact Creature — Thopter", "", opp), quicksmith, false, false, false},
	} {
		b := batchEntries{entries: []footprintEntry{c.e}}
		if got := b.mayMatch(me, c.w, boardTypeChange{cardTypes: c.typesChange}, false, c.valueChanges); got != c.want {
			t.Errorf("%s: mayMatch = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTemplateManaValue(t *testing.T) {
	for _, c := range []struct {
		name   string
		tmpl   Card
		mv     int
		wantOK bool
	}{
		{"a Thopter", Card{TypeLine: "Token Artifact Creature — Thopter"}, 0, true},
		{"a Treasure", Card{TypeLine: "Token Artifact — Treasure"}, 0, true},
		{"a costed token", Card{TypeLine: "Token Artifact", ManaCost: "{2}{U}"}, 3, true},
		{"no type line", Card{}, 0, false},
	} {
		mv, ok := templateManaValue(c.tmpl)
		if ok != c.wantOK || (ok && mv != c.mv) {
			t.Errorf("%s: templateManaValue = %d, %v, want %d, %v", c.name, mv, ok, c.mv, c.wantOK)
		}
	}
}
