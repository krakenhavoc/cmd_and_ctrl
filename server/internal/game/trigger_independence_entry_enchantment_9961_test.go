package game

import (
	"testing"

	"github.com/google/uuid"
)

// #9961: EntryWatch.Enchantment, constellation's "whenever an enchantment
// you control enters". A token is an enchantment only if its template's
// type line says so (a Role, a Shard), unless a static on the board could
// give it a type it was not printed with; a returned card might be one.
func TestEntryWatchEnchantmentFilter(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	tok := func(typeLine string, who uuid.UUID) footprintEntry {
		s := FootprintTokenStep(FootprintCreateToken, 1, Card{TypeLine: typeLine})
		return footprintEntry{controller: who, nonland: s.TokenNonland, typeLine: s.TokenTypeLine, token: true}
	}
	zombie := tok("Token Creature — Zombie", me)
	role := tok("Token Enchantment — Aura Role", me)
	spirit := tok("Token Enchantment Creature — Spirit", me)
	card := footprintEntry{controller: me} // a returned card: its type is unknown
	champion := EntryWatch{Enchantment: true, YourControl: true}
	for _, c := range []struct {
		name        string
		e           footprintEntry
		w           EntryWatch
		typesChange bool
		want        bool
	}{
		{"a Zombie", zombie, champion, false, false},
		{"a Zombie beside a type changer", zombie, champion, true, true},
		{"a Role", role, champion, false, true},
		{"an enchantment creature Spirit", spirit, champion, false, true},
		{"a returned card", card, champion, false, true},
		{"an opponent's Role", tok("Token Enchantment — Aura Role", opp), champion, false, false},
		{"a Role, a nontoken enchantment", role, EntryWatch{Enchantment: true, YourControl: true, Nontoken: true}, false, false},
	} {
		b := batchEntries{entries: []footprintEntry{c.e}}
		if got := b.mayMatch(me, c.w, boardTypeChange{cardTypes: c.typesChange}, false, false); got != c.want {
			t.Errorf("%s: mayMatch = %v, want %v", c.name, got, c.want)
		}
	}
	if !champion.Declared() {
		t.Error("an Enchantment filter isn't Declared: the check would not read it")
	}
}
