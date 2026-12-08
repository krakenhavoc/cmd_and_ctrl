package game

import (
	"testing"

	"github.com/google/uuid"
)

// counter_statics_test.go — S82 GAP10 seam S10-13 (ADR 0236): a counter kind
// whose effects are filed under CounterKey(kind) applies them to each
// permanent bearing such a counter, for as long as it has one, at the
// counter's timestamp.

const counterStaticsTestKind = "test-glow"

// withCounterStatics files a layer-4 "is an artifact in addition" effect
// under the test kind, and leaves every other key to the catalog.
func withCounterStatics(t *testing.T) {
	t.Helper()
	prev := CatalogStaticAbilities
	CatalogStaticAbilities = func(key string) []StaticAbility {
		if key == CounterKey(counterStaticsTestKind) {
			return []StaticAbility{{
				Label: "test — a permanent with a glow counter is also an artifact",
				Layer: Layer4Type,
				AppliesTo: func(target *Card, _ *Game, source *Card) bool {
					return target.InstanceID == source.InstanceID
				},
				Apply: func(c *Characteristic, _ *Card, _ *Game, _ *Card) {
					c.Types = append(c.Types, "Artifact")
				},
			}}
		}
		if prev != nil {
			return prev(key)
		}
		return nil
	}
	t.Cleanup(func() { CatalogStaticAbilities = prev })
}

func TestCounterStaticsApplyToTheBearerWhileTheCounterStays(t *testing.T) {
	withCounterStatics(t)
	g := newActiveGameWithSeats(t, 2)
	me := g.Seats[0]
	bear := NewCard("Test Bear", me.ID)
	bear.TypeLine = "Creature — Bear"
	other := NewCard("Other Bear", me.ID)
	other.TypeLine = "Creature — Bear"
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(bear)
		g.Battlefield.PushTop(other)
	})
	isArtifact := func(id uuid.UUID) bool {
		var c Card
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			c, _ = g.LookupCardForEffect(id)
		})
		return c.IsArtifact()
	}
	if isArtifact(bear.InstanceID) {
		t.Fatal("an artifact before any counter")
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear.InstanceID, counterStaticsTestKind, 1); err != nil {
			t.Fatalf("add: %v", err)
		}
	})
	if !isArtifact(bear.InstanceID) {
		t.Error("the bearer did not get the counter's effect")
	}
	if isArtifact(other.InstanceID) {
		t.Error("the effect reached a permanent with no such counter")
	}
	g.WithWriteLock(func() {
		c, _ := g.battlefieldCardLocked(bear.InstanceID)
		if _, ok := c.CounterStampedAt[counterStaticsTestKind]; !ok {
			t.Error("the counter was not stamped (CR 613.7c)")
		}
	})
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear.InstanceID, counterStaticsTestKind, -1); err != nil {
			t.Fatalf("remove: %v", err)
		}
	})
	if isArtifact(bear.InstanceID) {
		t.Error("the effect outlived the counter")
	}
}
