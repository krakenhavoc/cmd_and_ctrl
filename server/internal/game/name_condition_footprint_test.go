package game

import (
	"testing"

	"github.com/google/uuid"
)

// name_condition_footprint_test.go — #9901: what can change Guardian
// Project's name check (nameConditionSees).
func TestNameConditionSeesOnlyWhatCanChangeANameSet(t *testing.T) {
	you, them := uuid.New(), uuid.New()
	b := newTriggerAccess(you)
	b.nameReads = true
	b.nameEntered = Card{Name: "Twin Bear", TypeLine: "Creature — Bear"}
	for _, c := range []struct {
		name string
		a    func() triggerAccess
		want bool
	}{
		{"a draw", func() triggerAccess {
			a := newTriggerAccess(you)
			a.cards[you] = true
			a.draws[you] = 1
			a.emit(EventDrawCard)
			return a
		}, false},
		{"a life gain", func() triggerAccess {
			a := newTriggerAccess(you)
			a.life[you] = lifeUp
			a.emit(EventChangeLife)
			return a
		}, false},
		{"a token of another name", func() triggerAccess {
			a := newTriggerAccess(you)
			a.entries = append(a.entries, footprintEntry{controller: you, token: true, name: "Dragon"})
			a.tokenStep = true
			a.emit(EventTokenCreated, EventETB, EventZoneMove)
			a.tokenStep = false
			return a
		}, false},
		{"a token of the name under another player", func() triggerAccess {
			a := newTriggerAccess(them)
			a.entries = append(a.entries, footprintEntry{controller: them, token: true, name: "Twin Bear"})
			a.tokenStep = true
			a.emit(EventTokenCreated, EventETB, EventZoneMove)
			a.tokenStep = false
			return a
		}, false},
		{"a token of the name", func() triggerAccess {
			a := newTriggerAccess(you)
			a.entries = append(a.entries, footprintEntry{controller: you, token: true, name: "Twin Bear"})
			a.tokenStep = true
			a.emit(EventTokenCreated, EventETB, EventZoneMove)
			a.tokenStep = false
			return a
		}, true},
		{"a token copy (no name)", func() triggerAccess {
			a := newTriggerAccess(you)
			a.entries = append(a.entries, footprintEntry{controller: you, token: true})
			a.tokenStep = true
			a.emit(EventTokenCreated, EventETB, EventZoneMove)
			a.tokenStep = false
			return a
		}, true},
		{"a card entering", func() triggerAccess {
			a := newTriggerAccess(you)
			a.entries = append(a.entries, footprintEntry{controller: you})
			a.emit(EventETB, EventZoneMove)
			return a
		}, true},
		{"an entry the footprint doesn't place", func() triggerAccess {
			a := newTriggerAccess(you)
			a.emit(EventETB)
			return a
		}, true},
		{"a mill", func() triggerAccess {
			a := newTriggerAccess(you)
			a.cards[you] = true
			a.emit(EventMill, EventZoneMove)
			return a
		}, true},
		{"a team pump and a trample grant", func() triggerAccess {
			a := newTriggerAccess(you)
			id := uuid.New()
			a.pumped[id] = true
			a.keyworded = map[uuid.UUID]bool{id: true}
			a.writes[id] = true
			a.steps = []FootprintStep{{Kind: FootprintPumpEachCreature, N: 3}, {Kind: FootprintKeywordsOnYourCreatures, Keywords: []string{"trample"}}}
			return a
		}, false},
		{"a permanent changed", func() triggerAccess {
			a := newTriggerAccess(you)
			a.writes[uuid.New()] = true
			return a
		}, true},
	} {
		a := c.a()
		if got := nameConditionSees(&a, &b); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
