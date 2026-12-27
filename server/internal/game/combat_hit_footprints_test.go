package game

import (
	"testing"

	"github.com/google/uuid"
)

// combat_hit_footprints_test.go — #8742: what another item of the batch
// may do beside "gain control of all artifacts that player controls" and
// "that player loses half their life".
func TestCombatHitConflict(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	me, victim := g.Seats[0].ID, g.Seats[1].ID
	entry := func(p uuid.UUID, typeLine string) triggerAccess {
		a := newTriggerAccess(me)
		a.emit(EventETB)
		a.entries = []footprintEntry{{controller: p, typeLine: typeLine}}
		return a
	}
	with := func(f func(a *triggerAccess)) triggerAccess {
		a := newTriggerAccess(me)
		f(&a)
		return a
	}
	takes := with(func(a *triggerAccess) { a.takesArtifactsOf = victim })
	halves := with(func(a *triggerAccess) { a.halvesLifeOf = victim })
	for _, c := range []struct {
		name string
		a, b triggerAccess
		want bool
	}{
		{"an artifact enters under them", entry(victim, "Token Artifact — Treasure"), takes, true},
		{"an artifact enters under me", entry(me, "Token Artifact — Treasure"), takes, false},
		{"a creature enters under them", entry(victim, "Token Creature — Bear"), takes, false},
		{"an untyped permanent enters under them", entry(victim, ""), takes, true},
		{"an entry nobody described", with(func(a *triggerAccess) { a.emit(EventETB) }), takes, true},
		{"another control change", with(func(a *triggerAccess) { a.emit(EventControlChanged) }), takes, true},
		{"a type given to a permanent", with(func(a *triggerAccess) { a.grantsTypes = true }), takes, true},
		{"they gain life", with(func(a *triggerAccess) { a.life[victim] = lifeUp }), halves, true},
		{"they lose life", with(func(a *triggerAccess) { a.life[victim] = lifeDown }), halves, true},
		{"I gain life", with(func(a *triggerAccess) { a.life[me] = lifeUp }), halves, false},
	} {
		if got := g.combatHitConflictLocked(&c.a, &c.b).reason != ""; got != c.want {
			t.Errorf("%s: conflict = %v, want %v", c.name, got, c.want)
		}
	}
}

// A tapped artifact land that changes sides arrives under its new
// controller, so "untap all lands you control" untaps it only when that
// comes second.
func TestATakenArtifactLandJoinsTheLandsAnUntapReads(t *testing.T) {
	g := newActiveGameWithSeats(t, 2)
	me, victim := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		for _, c := range []struct {
			typeLine string
			want     bool
		}{{"Artifact Land", true}, {"Artifact", false}} {
			g.Battlefield.Cards = []Card{{InstanceID: uuid.New(), Name: "Vault", TypeLine: c.typeLine, Owner: victim.ID, Controller: victim.ID, Tapped: true}}
			takes, untaps := newTriggerAccess(me.ID), newTriggerAccess(me.ID)
			if !g.addGainControlOfArtifactsLocked(&takes, me.ID, victim) {
				t.Fatalf("%s: refused", c.typeLine)
			}
			untaps.landSetReads = true
			if got := takes.entersUnder(me.ID) && g.entryJoinsReadSetLocked(&takes, &untaps); got != c.want {
				t.Errorf("%s: joins the lands = %v, want %v", c.typeLine, got, c.want)
			}
		}
	})
}
