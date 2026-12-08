package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// S9-15 (#6479): "it becomes a Zombie in addition to its other types", said
// of a creature spell on the stack. The spell is a Zombie and keeps its own
// types while on the stack, and the permanent it becomes is one too
// (CR 400.7a). A set of creature types with a later timestamp replaces both.
func TestAddedSubtypeOnASpellShowsOnTheStackAndCarriesOver(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	c := NewCard("Test Ogre", me.ID)
	c.TypeLine = "Creature — Ogre"
	c.Power, c.Toughness, c.Controller = 2, 2, me.ID
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	var ok bool
	g.WithWriteLock(func() {
		ok = g.ModifySpellForEffect(uuid.New(), c.InstanceID, []Mod{AddSubtypesMod("Zombie")}, IndefiniteDuration(), "test zombie")
	})
	if !ok {
		t.Fatal("the subtype was not added to the spell")
	}
	var subs []string
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if s := g.spellCardOnStackLocked(c.InstanceID); s != nil {
			subs = effectiveOf(s).Subtypes
		}
	})
	if !slices.Contains(subs, "Zombie") || !slices.Contains(subs, "Ogre") {
		t.Fatalf("spell subtypes %v, want Ogre and Zombie", subs)
	}
	resolveTop(t, g)
	perm := findBattlefieldCard(g, c.InstanceID)
	if perm == nil {
		t.Fatal("the creature did not enter")
	}
	if eff := effectiveOf(perm); !slices.Contains(eff.Subtypes, "Zombie") || !slices.Contains(eff.Subtypes, "Ogre") {
		t.Fatalf("permanent subtypes %v, want Ogre and Zombie", eff.Subtypes)
	}
}

// The resolving-parent reflexive door refuses a source that is not the one
// resolving.
func TestReflexiveFromResolvingRefusesAnotherSource(t *testing.T) {
	g := newActiveGame(t)
	g.WithWriteLock(func() {
		if g.QueueReflexiveTriggerFromResolvingForEffect(uuid.New(), ReflexiveTrigger{Label: "x"}) {
			t.Error("queued with nothing resolving")
		}
	})
}
