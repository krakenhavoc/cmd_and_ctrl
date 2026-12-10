package game

import "testing"

// remembered_choice_test.go — S82 GAP11 seam S11-10 (#6479): the option a
// modal trigger chose is written to its source card when the clause names
// its options (ModeSpec.RememberAs), and the card keeps it through a zone
// change.

func TestAChosenModeIsRememberedOnTheSourceCard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushBattlefieldForTest(g, me.ID, "Battle", "Battle — Siege", "some-battle")
	spec := &ModeSpec{Options: []ModeOption{{Label: "Bolas"}, {Label: "Ugin"}}, Min: 1, Max: 1, RememberAs: []string{"Bolas", "Ugin"}}
	g.WithWriteLock(func() {
		g.queueHarvestedTriggerLocked(&StackItem{SourceCardID: id, Controller: me.ID, Modes: []int{1}, modeSpec: spec})
	})
	var got string
	g.ReadSnapshot(func() { got = g.RememberedChoiceForEffect(&StackItem{SourceCardID: id}) })
	if got != "Ugin" {
		t.Fatalf("remembered %q, want Ugin", got)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneExile}, id); err != nil {
		t.Fatalf("exile: %v", err)
	}
	g.ReadSnapshot(func() { got = g.RememberedChoiceForEffect(&StackItem{SourceCardID: id}) })
	if got != "Ugin" {
		t.Errorf("remembered %q in exile, want Ugin", got)
	}
}

func TestAModeClauseWithoutNamesRemembersNothing(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushBattlefieldForTest(g, me.ID, "Charm", "Creature — Bear", "some-creature")
	spec := &ModeSpec{Options: []ModeOption{{Label: "A"}, {Label: "B"}}, Min: 1, Max: 1}
	g.WithWriteLock(func() {
		g.queueHarvestedTriggerLocked(&StackItem{SourceCardID: id, Controller: me.ID, Modes: []int{0}, modeSpec: spec})
	})
	var got string
	g.ReadSnapshot(func() { got = g.RememberedChoiceForEffect(&StackItem{SourceCardID: id}) })
	if got != "" {
		t.Errorf("remembered %q with no RememberAs", got)
	}
}
