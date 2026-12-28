package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// kickedThenMirrorweave casts the creature kicked, then turns it into a copy of
// an opponent's creature until end of turn, through a save and a restore.
func kickedThenMirrorweave(t *testing.T, name, cost, oracle, ontoName, onto string) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := effectstest.HandCardFull(me, name, "Creature — Beast", cost, oracle, nil)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast %s kicked: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	model := effectstest.B12Push(g, them.ID, ontoName, "Creature — Beast", onto, 1, 1)
	effectstest.CastCatalogSpell(t, g, "Mirrorweave", "Instant", "026b7221-0caf-4c8b-8c1b-e7de836797b7", effectstest.CardTarget(model))
	effectstest.PassPriorityAroundTable(t, g)
	g = effectstest.RestoreRoundTrip(t, g, true)
	if c, _ := g.LookupCardForEffect(id); c.Name != ontoName {
		t.Fatalf("%s is %q, want a copy of %s", name, c.Name, ontoName)
	}
	return g, id
}

// "If it was kicked" is linked to the kicker printed beside it (CR 607.2i), and
// the pair a permanent acquires by becoming a copy can't be linked to the kicker
// of the card it was (CR 607.5). When the copy ends, it was kicked again.
func TestAKickedCreatureThatBecomesACopyOfAKickerCardWasNotKicked(t *testing.T) {
	const skeleton, kavu, squadron = "712d7eb4-4044-4852-a5da-57635d3086b0", "5f9a968d-cc23-46d3-b28f-3779dd89c531", "109f7a7d-dc08-4c8f-8065-93c620a9194e"
	for _, tc := range []struct {
		name, cost, oracle, ontoName, onto, keyword string
	}{
		{"Urborg Skeleton", "{B}", skeleton, "Pouncing Kavu", kavu, "haste"},
		{"Pouncing Kavu", "{1}{R}", kavu, "Faerie Squadron", squadron, "flying"},
	} {
		g, id := kickedThenMirrorweave(t, tc.name, tc.cost, tc.oracle, tc.ontoName, tc.onto)
		if effectstest.HasKeywordOf(g, id, tc.keyword) {
			t.Errorf("a kicked %s that became %s has %s, as though that had been kicked", tc.name, tc.ontoName, tc.keyword)
		}
		effectstest.AdvancePastCleanupForTest(t, g)
		if c, _ := g.LookupCardForEffect(id); c.Name != tc.name || game.CardKickedTimes(c) != 1 {
			t.Errorf("after the copy ended it is %q, kicked %d times, want %s kicked once", c.Name, game.CardKickedTimes(c), tc.name)
		}
	}
}

// The other direction: Skizzik is sacrificed at the end step "if this creature
// wasn't kicked".
func TestAKickedCreatureThatBecomesASkizzikIsSacrificed(t *testing.T) {
	g, id := kickedThenMirrorweave(t, "Urborg Skeleton", "{B}", "712d7eb4-4044-4852-a5da-57635d3086b0", "Skizzik", "0c77d37e-791c-415e-b369-55e93147ec34")
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(id) {
		t.Error("a kicked creature that became a Skizzik was kept past the end step by the other card's kicker")
	}
}
