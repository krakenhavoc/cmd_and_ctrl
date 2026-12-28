package game

import (
	"testing"

	"github.com/google/uuid"
)

// An added token goes where the group it matches goes, with that group's
// counters, and without the keywords it was granted: those are abilities the
// other tokens were created with (Chatterfang's ruling).
func TestAddThatManyTokensMatchesEachGroup(t *testing.T) {
	soldier := Card{Name: "Soldier", TypeLine: "Token Creature — Soldier"}
	squirrel := Card{Name: "Squirrel", TypeLine: "Token Creature — Squirrel"}
	ann, bob := uuid.New(), uuid.New()
	ev := &ReplacementEvent{Kind: RepEventCreateTokens, TokenGroups: []TokenGroup{
		{Template: soldier, Count: 1, Attacking: ann, Tag: ann,
			Entry: TokenEntryOptions{Tapped: true, Counters: map[string]int{CounterPlusOne: 2}, Keywords: []string{"haste"}}},
		{Template: soldier, Count: 0},
		{Template: soldier, Count: 2, Attacking: bob},
		{Template: Card{Name: "Hydra", TypeLine: "Token Creature — Hydra"}, Count: 1, Attacking: bob},
	}}
	ev.AddThatManyTokens(squirrel)
	added := ev.TokenGroups[4:]
	if len(added) != 2 || added[0].Count != 1 || added[1].Count != 3 {
		t.Fatalf("added %+v, want one Squirrel for the first group and three for the two alike", added)
	}
	if a := added[0]; a.Attacking != ann || !a.Entry.Tapped || a.Entry.Counters[CounterPlusOne] != 2 {
		t.Errorf("the first Squirrel is %+v, want it tapped, attacking and with the counters", a)
	}
	if a := added[0]; len(a.Entry.Keywords) != 0 || a.Tag != uuid.Nil {
		t.Errorf("the first Squirrel is %+v, want no granted keyword and no tag", a)
	}
	if a := added[1]; a.Attacking != bob || a.Entry.Tapped || len(a.Entry.Counters) != 0 {
		t.Errorf("the other Squirrels are %+v, want them attacking and nothing more", a)
	}
	added[0].Entry.Counters[CounterPlusOne] = 9
	if ev.TokenGroups[0].Entry.Counters[CounterPlusOne] != 2 {
		t.Error("the Squirrel shares its counters map with the Soldier")
	}
}
