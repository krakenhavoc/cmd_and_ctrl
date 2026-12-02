package game

import "testing"

// buddy_list_test.go — Player.BuddyList (Champion of the Hareish, #5465).

func TestBuddyListWritesOnceAndRoundTrips(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	var wrote [4]bool
	g.WithWriteLock(func() {
		wrote[0] = g.WriteOnBuddyListForEffect(me.ID, me.ID, "rabbit")
		wrote[1] = g.WriteOnBuddyListForEffect(me.ID, me.ID, "Rabbit")
		wrote[2] = g.WriteOnBuddyListForEffect(me.ID, me.ID, "Soldier")
		wrote[3] = g.WriteOnBuddyListForEffect(me.ID, me.ID, "Island")
	})
	if wrote != [4]bool{true, false, true, false} {
		t.Fatalf("writes = %v; want Rabbit, not again, Soldier, and no non-type", wrote)
	}
	var list []string
	var on bool
	g.WithWriteLock(func() {
		list = g.BuddyListForEffect(me.ID)
		on = g.OnBuddyListForEffect(me.ID, "soldier")
	})
	if len(list) != 2 || list[0] != "Rabbit" || list[1] != "Soldier" || !on {
		t.Fatalf("list %v, Soldier on it %v", list, on)
	}
	if other := g.Seats[1]; len(other.BuddyList) != 0 {
		t.Fatal("another player's list was written")
	}
	back := matchRoundTrip(t, g)
	if got := back.Seats[0].BuddyList; len(got) != 2 || got[1] != "Soldier" {
		t.Fatalf("restored list %v", got)
	}
	clone := g.Clone()
	g.WithWriteLock(func() { g.WriteOnBuddyListForEffect(me.ID, me.ID, "Elf") })
	if len(clone.Seats[0].BuddyList) != 2 {
		t.Fatal("the clone shares the list")
	}
}
