package game

import (
	"testing"

	"github.com/google/uuid"
)

// target_relation_permanent_type_test.go — #5520: "two target permanents
// that share a permanent type" (Role Reversal). CR 110.4: "There are six
// permanent types: artifact, battle, creature, enchantment, land, and
// planeswalker." CR 601.2c judges the pair as it is announced and CR 608.2b
// again as it resolves; both read TargetRelationMatchesForEffect.

func TestSharesPermanentTypeRelation(t *testing.T) {
	g := newActiveGame(t)
	a, b := g.Seats[0], g.Seats[1]
	push := func(owner uuid.UUID, typeLine string) uuid.UUID {
		c := NewCard(typeLine, owner)
		c.TypeLine, c.Controller = typeLine, owner
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	golem := push(a.ID, "Artifact Creature — Golem")
	bear := push(b.ID, "Creature — Bear")
	island := push(b.ID, "Basic Land — Island")
	relic := push(b.ID, "Artifact")
	kindredArt := push(a.ID, "Kindred Artifact — Faerie")
	kindredEnch := push(b.ID, "Kindred Enchantment — Faerie")
	clause := &TargetClause{Zones: []ZoneKind{ZoneBattlefield}, Min: 1, Max: 1,
		Relation: &TargetRelation{Slot: 0, Kind: TargetSharesPermanentType}}
	for _, tc := range []struct {
		name         string
		anchor, pick uuid.UUID
		want         bool
	}{
		{"artifact creature and creature", golem, bear, true},
		{"artifact creature and artifact", golem, relic, true},
		{"artifact creature and land", golem, island, false},
		{"kindred artifact and kindred enchantment", kindredArt, kindredEnch, false},
		{"kindred artifact and artifact", kindredArt, relic, true},
	} {
		var got bool
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			targets := []TargetRef{{Kind: TargetCard, ID: tc.anchor, Slot: 0}, {Kind: TargetCard, ID: tc.pick, Slot: 1}}
			got = g.TargetRelationMatchesForEffect(clause, targets[1], targets)
		})
		if got != tc.want {
			t.Errorf("%s: shares a permanent type = %v, want %v", tc.name, got, tc.want)
		}
	}
	// An anchor that has left the battlefield anchors nothing (CR 608.2b).
	if _, err := g.Battlefield.Remove(golem); err != nil {
		t.Fatal(err)
	}
	var got bool
	g.WithWriteLock(func() {
		targets := []TargetRef{{Kind: TargetCard, ID: golem, Slot: 0}, {Kind: TargetCard, ID: bear, Slot: 1}}
		got = g.TargetRelationMatchesForEffect(clause, targets[1], targets)
	})
	if got {
		t.Error("a departed anchor still related the pick")
	}
}
