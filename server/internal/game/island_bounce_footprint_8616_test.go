package game

import (
	"testing"

	"github.com/google/uuid"
)

// island_bounce_footprint_8616_test.go — #8616: Scourge of Fleets' bounce
// (FootprintBounceOpponentsCreaturesByIslands) reads its controller's
// Islands and the creatures their opponents control. An item beside it that
// changes neither is read past; one that adds an Island, puts a creature
// under an opponent, changes a land of theirs beyond its counters, or
// pumps a creature the count reads, is not.

func TestIslandBounceBesideWhatItReads(t *testing.T) {
	f := newCondFixture(t)
	island, forest, bear := uuid.New(), uuid.New(), uuid.New()
	f.g.Battlefield.PushTop(Card{InstanceID: island, Name: "Island", TypeLine: "Basic Land — Island", Owner: f.me.ID, Controller: f.me.ID})
	f.g.Battlefield.PushTop(Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: f.me.ID, Controller: f.me.ID})
	f.g.Battlefield.PushTop(Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Owner: f.opp.ID, Controller: f.opp.ID})
	scourge := f.accessFrom(t, f.src, nil, FootprintStep{Kind: FootprintBounceOpponentsCreaturesByIslands})
	if !scourge.writes[bear] || !scourge.reads[island] || scourge.reads[forest] {
		t.Fatalf("reads %v, writes %v: want the Island read and the Bear written, the Forest untouched", scourge.reads, scourge.writes)
	}
	opponents := func(steps ...FootprintStep) triggerAccess {
		item := f.item()
		item.Controller = f.opp.ID
		a := newTriggerAccess(item.Controller)
		a.source = item.SourceCardID
		for _, s := range steps {
			if !f.g.addFootprintStepLocked(&a, item, s, nil) {
				t.Fatalf("the check refused %+v", steps)
			}
		}
		f.g.markRulesLocked(&a)
		a.steps = steps
		return a
	}
	bird := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Creature — Bird", TokenNonland: true, TokenName: "Bird"}
	for name, c := range map[string]struct {
		other    triggerAccess
		conflict bool
	}{
		"a life gain":                      {other: f.accessFrom(t, f.src, nil, gainOne)},
		"a Bird token under me":            {other: f.accessFrom(t, f.src, nil, bird)},
		"a counter taken off my Forest":    {other: f.accessFrom(t, forest, nil, FootprintStep{Kind: FootprintRemoveCounterFromSource, N: 1, Counter: "slumber"})},
		"my Forest tapped":                 {other: f.accessFrom(t, forest, nil, FootprintStep{Kind: FootprintTapSource}), conflict: true},
		"an Island token under me":         {other: f.accessFrom(t, f.src, nil, FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Land — Island", TokenName: "Island"}), conflict: true},
		"a Bird token under an opponent":   {other: opponents(bird), conflict: true},
		"a counter on the opponent's Bear": {other: f.accessFrom(t, bear, nil, FootprintStep{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}), conflict: true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := f.conflict(scourge, c.other); (got != "") != c.conflict {
				t.Errorf("conflict %q, want one: %v", got, c.conflict)
			}
		})
	}
}
