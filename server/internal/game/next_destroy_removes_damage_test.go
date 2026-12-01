package game

import (
	"testing"

	"github.com/google/uuid"
)

// next_destroy_removes_damage_test.go — S82 (#5641): Pyramids' "The next
// time target land would be destroyed this turn, remove all damage marked
// on it instead" (ModNextDestroyRemovesDamage). CR 614.1a, 701.8a, 120.6.

// pushCreatureLand is a 1/1 land creature.
func pushCreatureLand(g *Game, controller uuid.UUID) uuid.UUID {
	return pushTypedTestCard(g, Card{Name: "Dryad Arbor", TypeLine: "Land Creature — Forest Dryad",
		Power: 1, Toughness: 1, Owner: controller, Controller: controller})
}

func registerNextDestroyRemovesDamage(t *testing.T, g *Game, id uuid.UUID) {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() {
		ok = g.NextDestroyRemovesDamageThisTurnForEffect(uuid.Nil, id, "Pyramids")
	})
	if !ok {
		t.Fatal("no record written")
	}
}

// CR 614.1a, 120.6: the destruction is replaced — the land stays, untapped
// and not regenerated, its marked damage is gone, and the record is spent.
func TestNextDestroyRemovesDamageReplacesADestruction(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	land := pushLandForTest(g, me, "Forest", "Basic Land — Forest")
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, land)
		c.DamageMarked = 3
		c.MarkedLethalByDeathtouch = true
	})
	registerNextDestroyRemovesDamage(t, g, land)

	destroyForTest(t, g, land)

	if z := zoneOf(t, g, land); z != ZoneBattlefield {
		t.Fatalf("the land went to %q, want it still on the battlefield", z)
	}
	g.ReadSnapshot(func() {
		c := findBattlefieldCard(g, land)
		if c.DamageMarked != 0 || c.MarkedLethalByDeathtouch {
			t.Errorf("damage %d (deathtouch %v) left on it, want all removed (CR 120.6)", c.DamageMarked, c.MarkedLethalByDeathtouch)
		}
		if c.Tapped {
			t.Error("it was tapped: this is not a regeneration (CR 614.8)")
		}
		if n := g.NextDestroyRemovesDamageOn(land); n != 0 {
			t.Errorf("%d records left, want the one spent", n)
		}
	})
	for _, ev := range g.Events {
		if ev.Kind == EventRegenerated {
			t.Error("EventRegenerated was emitted: the land did not regenerate")
		}
	}
}

// "The next time": one destruction spends it, the second destroys the land.
func TestNextDestroyRemovesDamageIsSpentByOneDestruction(t *testing.T) {
	g := newActiveGame(t)
	land := pushLandForTest(g, g.Seats[0].ID, "Forest", "Basic Land — Forest")
	registerNextDestroyRemovesDamage(t, g, land)
	destroyForTest(t, g, land)
	if z := zoneOf(t, g, land); z != ZoneBattlefield {
		t.Fatalf("the first destruction moved it to %q", z)
	}
	destroyForTest(t, g, land)
	if z := zoneOf(t, g, land); z != ZoneGraveyard {
		t.Errorf("the second destruction moved it to %q, want the graveyard", z)
	}
}

// CR 701.19c reads regeneration only: "can't be regenerated" does not stop
// this replacement.
func TestNextDestroyRemovesDamageIgnoresCantBeRegenerated(t *testing.T) {
	g := newActiveGame(t)
	land := pushLandForTest(g, g.Seats[0].ID, "Forest", "Basic Land — Forest")
	registerNextDestroyRemovesDamage(t, g, land)
	destroyForTest(t, g, land, DestroyOptions{CantBeRegenerated: true})
	if z := zoneOf(t, g, land); z != ZoneBattlefield {
		t.Errorf("the land went to %q, want it saved", z)
	}
}

// CR 701.8a: only a destruction. A sacrifice is not one: the land goes and
// the record stays unspent (and then dies with the object, CR 400.7).
func TestNextDestroyRemovesDamageDoesNotReplaceASacrifice(t *testing.T) {
	g := newActiveGame(t)
	land := pushLandForTest(g, g.Seats[0].ID, "Forest", "Basic Land — Forest")
	registerNextDestroyRemovesDamage(t, g, land)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(land); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
	})
	if z := zoneOf(t, g, land); z != ZoneGraveyard {
		t.Errorf("the sacrificed land went to %q, want the graveyard", z)
	}
}

// CR 120.6, 704.5g: lethal damage on a land creature is a destruction by
// state-based action; the record removes the damage, so the SBA does not
// find it lethal again on the next pass.
func TestNextDestroyRemovesDamageSavesALandCreatureFromLethalDamage(t *testing.T) {
	g := newActiveGame(t)
	land := pushCreatureLand(g, g.Seats[0].ID)
	registerNextDestroyRemovesDamage(t, g, land)
	g.WithWriteLock(func() {
		findBattlefieldCard(g, land).DamageMarked = 1
	})
	g.RunStateChecksForTest()
	if z := zoneOf(t, g, land); z != ZoneBattlefield {
		t.Fatalf("the land creature went to %q, want it saved", z)
	}
	g.ReadSnapshot(func() {
		if d := findBattlefieldCard(g, land).DamageMarked; d != 0 {
			t.Errorf("%d damage left, want 0", d)
		}
	})
}

// CR 514.2: "this turn" ends at cleanup; a destruction next turn destroys it.
func TestNextDestroyRemovesDamageEndsAtCleanup(t *testing.T) {
	g := newActiveGame(t)
	land := pushLandForTest(g, g.Seats[0].ID, "Forest", "Basic Land — Forest")
	registerNextDestroyRemovesDamage(t, g, land)
	g.WithWriteLock(func() { g.sweepTurnEndLocked() })
	destroyForTest(t, g, land)
	if z := zoneOf(t, g, land); z != ZoneGraveyard {
		t.Errorf("after cleanup the land went to %q, want the graveyard", z)
	}
}

// CR 400.7: the record is pinned to the object; another land is not
// covered, and nothing is registered for a card that is not there.
func TestNextDestroyRemovesDamageIsPinnedToItsLand(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	land := pushLandForTest(g, me, "Forest", "Basic Land — Forest")
	other := pushLandForTest(g, me, "Island", "Basic Land — Island")
	registerNextDestroyRemovesDamage(t, g, land)
	destroyForTest(t, g, other)
	if z := zoneOf(t, g, other); z != ZoneGraveyard {
		t.Errorf("the other land went to %q, want the graveyard", z)
	}
	g.WithWriteLock(func() {
		if g.NextDestroyRemovesDamageThisTurnForEffect(uuid.Nil, other, "Pyramids") {
			t.Error("a record was written for a land in the graveyard")
		}
	})
}

// The record is a restore point: it survives a snapshot round trip and
// still replaces the destruction.
func TestNextDestroyRemovesDamageSurvivesARestore(t *testing.T) {
	g := newActiveGame(t)
	land := pushLandForTest(g, g.Seats[0].ID, "Forest", "Basic Land — Forest")
	registerNextDestroyRemovesDamage(t, g, land)
	_, restored := roundTrip(t, g)
	destroyForTest(t, restored, land)
	if z := zoneOf(t, restored, land); z != ZoneBattlefield {
		t.Errorf("after a restore the land went to %q, want it saved", z)
	}
}
