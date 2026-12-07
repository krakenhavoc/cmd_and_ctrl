package game

import (
	"testing"
)

// copy_lost_abilities_test.go — S8-23 (CR 707.9b): "a copy of this,
// except it doesn't have this ability". The exception is a copiable value
// (Card.CopyLostAbilities, PrintedValues.LoseOwnAbility): the row is gone
// from the copy from the start, from a copy of the copy, through a
// restore and a clone, and the object that moves to a new zone has its
// own definition again (CR 400.7).

func pushLostRowsCopy(t *testing.T, g *Game, lost ...OwnAbilityRemoval) (idOf func() *Card) {
	t.Helper()
	id := pushOARCreature(g, g.Seats[0].ID)
	g.WithWriteLock(func() {
		c, _ := g.battlefieldCardLocked(id)
		v := CopiableValuesOf(*c)
		for _, r := range lost {
			v.LoseOwnAbility(r.Slot, r.Row)
		}
		// The permanent becomes a copy of itself with the exception, as
		// a Clone's entry does (applyCopy keeps its own values aside).
		c.applyCopy(v, *c)
		g.layerVersion.Add(1)
	})
	return func() *Card {
		c, _ := g.battlefieldCardLocked(id)
		return c
	}
}

func TestACopyExceptionLeavesOutOneOwnRowPerSlot(t *testing.T) {
	for _, tc := range []struct {
		name              string
		lost              OwnAbilityRemoval
		reps, trigs, acts string
	}{
		{"a triggered", OwnAbilityRemoval{Slot: AbilitySlotTriggered, Row: 0}, "rep-0,rep-1", "trig-1", "act-0,act-1"},
		{"a replacement", OwnAbilityRemoval{Slot: AbilitySlotReplacement, Row: 1}, "rep-0", "trig-0,trig-1", "act-0,act-1"},
		{"an activated", OwnAbilityRemoval{Slot: AbilitySlotActivated, Row: 1}, "rep-0,rep-1", "trig-0,trig-1", "act-0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubOwnAbilityCatalog(t)
			g := newActiveGame(t)
			card := pushLostRowsCopy(t, g, tc.lost)
			reps, trigs, acts, _ := oarRows(t, g, card().InstanceID)
			if !oarSame(reps, splitComma(tc.reps)) || !oarSame(trigs, splitComma(tc.trigs)) || !oarSame(acts, splitComma(tc.acts)) {
				t.Errorf("rows = %v / %v / %v", reps, trigs, acts)
			}
		})
	}
}

func splitComma(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}

// CR 707.9b: the exception is part of the copiable values, so a copy of
// the copy lacks the row too.
func TestACopyOfTheCopyLacksTheRowToo(t *testing.T) {
	stubOwnAbilityCatalog(t)
	g := newActiveGame(t)
	card := pushLostRowsCopy(t, g, OwnAbilityRemoval{Slot: AbilitySlotTriggered, Row: 0})
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		v := CopiableValuesOf(*card())
		if len(v.CopyLostAbilities) != 1 || v.CopyLostAbilities[0].Row != 0 {
			t.Fatalf("the copiable values lost the exception: %+v", v.CopyLostAbilities)
		}
		other := Card{OracleID: v.OracleID, CopyLostAbilities: v.CopyLostAbilities}
		got := CatalogTriggers(CatalogAbilityKey(other))
		if len(got) != 1 || got[0].Key != "trig-1" {
			t.Errorf("off the battlefield the copy's triggers are %v, want only trig-1", got)
		}
	})
}

func TestTheExceptionSurvivesARestoreAndAClone(t *testing.T) {
	stubOwnAbilityCatalog(t)
	g := newActiveGame(t)
	card := pushLostRowsCopy(t, g, OwnAbilityRemoval{Slot: AbilitySlotTriggered, Row: 1})
	id := card().InstanceID
	restored, err := g.CaptureSnapshot().RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	if _, trigs, _, _ := oarRows(t, restored, id); !oarSame(trigs, []string{"trig-0"}) {
		t.Errorf("restored triggers = %v, want only trig-0", trigs)
	}
	if _, trigs, _, _ := oarRows(t, g.Clone(), id); !oarSame(trigs, []string{"trig-0"}) {
		t.Errorf("cloned triggers = %v, want only trig-0", trigs)
	}
}

// CR 400.7: the card that leaves is a new object with its own text: the
// battlefield-leave path puts a copy's own values back (restorePrintedSelf).
func TestTheExceptionDoesNotFollowTheCardToANewZone(t *testing.T) {
	stubOwnAbilityCatalog(t)
	g := newActiveGame(t)
	card := pushLostRowsCopy(t, g, OwnAbilityRemoval{Slot: AbilitySlotTriggered, Row: 0})
	g.WithWriteLock(func() {
		c := card()
		c.restorePrintedSelf()
		if len(c.CopyLostAbilities) != 0 {
			t.Errorf("the card's own values keep %v", c.CopyLostAbilities)
		}
		if got := CatalogTriggers(CatalogAbilityKey(Card{OracleID: c.OracleID, CopyLostAbilities: c.CopyLostAbilities})); len(got) != 2 {
			t.Errorf("the card has %d triggers, want both", len(got))
		}
	})
}
