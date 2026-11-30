package game

import (
	"slices"
	"testing"
)

// exiled_counter_keywords_test.go — #5458: the read behind Rayami, First of
// the Fallen's static (CR 613.1f): keywords of creature cards in exile with
// a counter, protection with its quality (CR 702.16a), a keyword counter on
// an exiled card counting (CR 122.1b), a face-down card giving nothing
// (CR 406.3).
func TestKeywordsOfExiledCreatureCardsWithCounter(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	prot, ok := ProtectionTokens("Protection from red")
	if !ok {
		t.Fatal("no protection token")
	}
	push := func(name, typeLine string, counters map[string]int, faceDown bool, kws ...string) {
		c := NewCard(name, me.ID)
		c.TypeLine = typeLine
		c.Keywords = kws
		c.Counters = counters
		c.FaceDown = faceDown
		g.Exile.PushTop(c)
	}
	blood := func() map[string]int { return map[string]int{"blood": 1} }
	push("Flyer", "Creature — Bird", blood(), false, "flying", "defender")
	push("Warded", "Creature — Knight", blood(), false, prot[0])
	push("Warded Twin", "Creature — Knight", blood(), false, prot[0])
	push("Countered", "Creature — Ox", map[string]int{"blood": 1, "trample": 1}, false)
	push("No Counter", "Creature — Wurm", nil, false, "reach")
	push("Relic", "Artifact", blood(), false, "vigilance")
	push("Hidden", "Creature — Spy", blood(), true, "menace")

	var got []string
	g.WithWriteLock(func() {
		got = g.KeywordsOfExiledCreatureCardsWithCounterLocked("blood", []string{"flying", "trample", "reach", "vigilance", "menace", "defender"}, true)
	})
	want := []string{"flying", "trample", "defender", prot[0]}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	g.WithWriteLock(func() {
		got = g.KeywordsOfExiledCreatureCardsWithCounterLocked("blood", []string{"flying"}, false)
	})
	if !slices.Equal(got, []string{"flying"}) {
		t.Errorf("without protection: %q", got)
	}
	g.WithWriteLock(func() {
		got = g.KeywordsOfExiledCreatureCardsWithCounterLocked("", []string{"flying"}, true)
	})
	if got != nil {
		t.Errorf("an empty counter read %q", got)
	}
}
