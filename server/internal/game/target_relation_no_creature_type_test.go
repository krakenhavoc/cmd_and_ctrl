package game

import (
	"testing"

	"github.com/google/uuid"
)

// target_relation_no_creature_type_test.go — S82 gap batch c018: Rivals' Duel's
// "two target creatures that share no creature types", the complement of
// TargetSharesCreatureType on creature types after the layers (CR 205.3m).

func TestSharesNoCreatureTypeRelation(t *testing.T) {
	g := newActiveGame(t)
	a, b := g.Seats[0], g.Seats[1]
	push := func(owner uuid.UUID, name, typeLine string, keywords ...string) uuid.UUID {
		c := NewCard(name, owner)
		c.TypeLine, c.Controller, c.Keywords = typeLine, owner, keywords
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	bear := push(a.ID, "Bear", "Creature — Bear")
	otherBear := push(b.ID, "Bear Two", "Creature — Bear")
	elf := push(b.ID, "Elf", "Creature — Elf Warrior")
	warrior := push(a.ID, "Warrior", "Creature — Human Warrior")
	golem := push(b.ID, "Golem", "Artifact Creature — Golem")
	typeless := push(a.ID, "Typeless", "Creature")
	changeling := push(b.ID, "Shapeshifter", "Creature — Shapeshifter", "changeling")
	relic := push(b.ID, "Relic", "Artifact — Equipment")
	no := &TargetClause{Zones: []ZoneKind{ZoneBattlefield}, Min: 1, Max: 1,
		Relation: &TargetRelation{Slot: 0, Kind: TargetSharesNoCreatureType}}
	yes := &TargetClause{Zones: []ZoneKind{ZoneBattlefield}, Min: 1, Max: 1,
		Relation: &TargetRelation{Slot: 0, Kind: TargetSharesCreatureType}}
	for _, tc := range []struct {
		name         string
		anchor, pick uuid.UUID
		want         bool // shares no creature type
	}{
		{"two Bears share Bear", bear, otherBear, false},
		{"Bear and Elf Warrior share nothing", bear, elf, true},
		{"Elf Warrior and Human Warrior share Warrior", elf, warrior, false},
		{"Bear and Golem share nothing", bear, golem, true},
		{"a typeless creature shares nothing with a Bear", typeless, bear, true},
		{"a changeling shares with a creature that has a type", changeling, bear, false},
		{"a changeling shares nothing with a typeless creature", changeling, typeless, true},
		{"an Equipment subtype is not a creature type", bear, relic, true},
	} {
		var gotNo, gotYes bool
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			targets := []TargetRef{{Kind: TargetCard, ID: tc.anchor, Slot: 0}, {Kind: TargetCard, ID: tc.pick, Slot: 1}}
			gotNo = g.TargetRelationMatchesForEffect(no, targets[1], targets)
			gotYes = g.TargetRelationMatchesForEffect(yes, targets[1], targets)
		})
		if gotNo != tc.want {
			t.Errorf("%s: shares no creature type = %v, want %v", tc.name, gotNo, tc.want)
		}
		if gotNo == gotYes {
			t.Errorf("%s: the two relations agree (%v); they must be exact complements", tc.name, gotNo)
		}
	}
	// An anchor that has left the battlefield answers with the creature types it
	// last had (CR 608.2h): the Bear that died still shares Bear with the other.
	if _, err := g.Battlefield.Remove(bear); err != nil {
		t.Fatal(err)
	}
	var got bool
	g.WithWriteLock(func() {
		targets := []TargetRef{{Kind: TargetCard, ID: bear, Slot: 0}, {Kind: TargetCard, ID: elf, Slot: 1}}
		got = g.TargetRelationMatchesForEffect(no, targets[1], targets)
	})
	if got {
		t.Error("a departed anchor with no last-known information still anchored the relation")
	}
}
