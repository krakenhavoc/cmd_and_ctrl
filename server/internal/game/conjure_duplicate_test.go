package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// conjure_duplicate_test.go — S7-13 (#6479): "conjure a duplicate of
// <object> into <zone>" makes a new card from the object's own printed
// characteristics and its perpetual changes, and nothing else of it.

func conjureDuplicateForTest(t *testing.T, g *Game, who uuid.UUID, zone ZoneKind, of ...uuid.UUID) []uuid.UUID {
	t.Helper()
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		var err error
		ids, err = g.ConjureDuplicateForEffect(ConjureSpec{Player: who, Zone: zone}, of...)
		if err != nil {
			t.Fatalf("conjure duplicate: %v", err)
		}
	})
	return ids
}

// A duplicate of a damaged, tapped, countered creature with a perpetual
// +1/+1 is a fresh card in the conjurer's hand: the printed 2/2 plus the
// perpetual change, no counters, no damage, untapped, owned and known by
// the conjurer, marked conjured. The original is untouched.
func TestConjureDuplicateCopiesPrintedValuesAndPerpetualChangesOnly(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := pushScopedTestCreature(g, opp.ID, 2, 2)
	perpetuallyForTest(t, g, bear, ModifyPTMod(1, 1))
	g.WithWriteLock(func() {
		c := g.findCardByIDLocked(bear)
		c.OracleID = "bear-oracle"
		c.ManaCost = "{1}{G}"
		c.PerpetualKeywords = []string{"trample"}
		c.Counters = map[string]int{"+1/+1": 2}
		c.DamageMarked = 1
		c.Tapped = true
	})
	handBefore := me.Hand.Size()
	ids := conjureDuplicateForTest(t, g, me.ID, ZoneHand, bear)
	if len(ids) != 1 || ids[0] == bear {
		t.Fatalf("landed %v, want one new card", ids)
	}
	if me.Hand.Size() != handBefore+1 || me.Hand.Cards[me.Hand.Size()-1].InstanceID != ids[0] {
		t.Fatalf("my hand holds %d cards, want %d with the duplicate on top", me.Hand.Size(), handBefore+1)
	}
	dup := lookupForTest(t, g, ids[0])
	if dup.Owner != me.ID || dup.Controller != me.ID {
		t.Errorf("owner/controller = %v/%v, want the conjurer", dup.Owner, dup.Controller)
	}
	if !dup.Conjured {
		t.Error("the duplicate is not marked conjured")
	}
	if !dup.IsKnownTo(me.ID) || dup.IsKnownTo(opp.ID) {
		t.Error("a duplicate in a hand is known to its owner only")
	}
	if dup.Name != "Grizzly Bears" || dup.OracleID != "bear-oracle" || dup.ManaCost != "{1}{G}" {
		t.Errorf("printed values = %q %q %q, want the original's", dup.Name, dup.OracleID, dup.ManaCost)
	}
	if len(dup.Counters) != 0 || dup.DamageMarked != 0 || dup.Tapped {
		t.Errorf("game state came along: counters %v, damage %d, tapped %v", dup.Counters, dup.DamageMarked, dup.Tapped)
	}
	if p, tt := dup.CurrentPower(), dup.CurrentToughness(); p != 3 || tt != 3 {
		t.Errorf("duplicate P/T = %d/%d, want 3/3 (printed 2/2 and the perpetual +1/+1)", p, tt)
	}
	if len(dup.PerpetualKeywords) != 1 || dup.PerpetualKeywords[0] != "trample" {
		t.Errorf("perpetual keywords = %v, want [trample]", dup.PerpetualKeywords)
	}
	// The duplicate's record is its own: a later perpetual change to the
	// duplicate does not reach the original.
	perpetuallyForTest(t, g, ids[0], ModifyPTMod(5, 0))
	if p, _ := lookupForTest(t, g, bear).PerpetualPTDelta(); p != 1 {
		t.Errorf("original's perpetual delta = %d, want 1", p)
	}
	if orig := lookupForTest(t, g, bear); orig.Counters["+1/+1"] != 2 || !orig.Tapped || orig.Owner != opp.ID {
		t.Error("the original changed")
	}
}

// A duplicate of a Clone that copied something is a Clone: the copy
// effect applied to the permanent, not to the card (the CR 400.7
// battlefield-leave reading, restorePrintedSelf).
func TestConjureDuplicateOfACopyIsTheCardItself(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	clone := pushScopedTestCreature(g, me.ID, 4, 4)
	g.WithWriteLock(func() {
		c := g.findCardByIDLocked(clone)
		own := PrintedValues{Name: "Clone", TypeLine: "Creature — Shapeshifter", ManaCost: "{3}{U}", OracleID: "clone-oracle", Power: 0, Toughness: 0, VariableToughness: true}
		c.PrintedSelf = &own
		c.OracleID = "bear-oracle"
	})
	ids := conjureDuplicateForTest(t, g, me.ID, ZoneGraveyard, clone)
	if len(ids) != 1 {
		t.Fatalf("landed %v", ids)
	}
	dup := lookupForTest(t, g, ids[0])
	if dup.Name != "Clone" || dup.OracleID != "clone-oracle" || dup.ManaCost != "{3}{U}" {
		t.Errorf("duplicate is %q (%q), want Clone", dup.Name, dup.OracleID)
	}
	if me.Graveyard.Size() != 1 || me.Graveyard.Cards[0].InstanceID != ids[0] {
		t.Error("the duplicate is not in my graveyard")
	}
	for _, seat := range g.Seats {
		if !dup.IsKnownTo(seat.ID) {
			t.Error("a duplicate in a graveyard is public")
		}
	}
	if orig := lookupForTest(t, g, clone); orig.Name != "Grizzly Bears" {
		t.Errorf("the original is now %q", orig.Name)
	}
}

// A duplicate conjured onto the battlefield enters as a new permanent,
// through the ordinary entry, under the conjurer's control.
func TestConjureDuplicateOntoTheBattlefield(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	bear := pushScopedTestCreature(g, me.ID, 2, 2)
	perpetuallyForTest(t, g, bear, AddSubtypesMod("Robot"))
	before := g.Battlefield.Size()
	ids := conjureDuplicateForTest(t, g, me.ID, ZoneBattlefield, bear)
	if len(ids) != 1 || g.Battlefield.Size() != before+1 {
		t.Fatalf("landed %v, battlefield %d → %d", ids, before, g.Battlefield.Size())
	}
	dup := lookupForTest(t, g, ids[0])
	if !dup.Conjured || dup.Controller != me.ID {
		t.Error("the duplicate is not a conjured permanent I control")
	}
	if !slices.Contains(dup.Effective().Subtypes, "Robot") {
		t.Error("the duplicate lost the original's perpetual Robot subtype")
	}
}

// A token is not a card and has no printed card to duplicate, and an
// object that is gone duplicates nothing: neither is an error.
func TestConjureDuplicateOfATokenOrAMissingObjectIsNothing(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	tok := pushScopedTestCreature(g, me.ID, 1, 1)
	g.WithWriteLock(func() {
		g.findCardByIDLocked(tok).TypeLine = "Token Creature — Soldier"
	})
	handBefore := me.Hand.Size()
	if ids := conjureDuplicateForTest(t, g, me.ID, ZoneHand, tok, uuid.New()); len(ids) != 0 {
		t.Fatalf("landed %v, want nothing", ids)
	}
	if me.Hand.Size() != handBefore {
		t.Fatalf("hand holds %d cards", me.Hand.Size())
	}
}
