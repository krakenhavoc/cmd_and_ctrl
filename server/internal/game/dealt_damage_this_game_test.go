package game

import (
	"testing"

	"github.com/google/uuid"
)

// dealt_damage_this_game_test.go — the S82 game-long-damage-record seam (The
// Fallen): what an object has dealt damage to this game. The card is in
// cards/effects (the_fallen_test.go).

func pushTestPlaneswalker(g *Game, owner uuid.UUID, loyalty int) uuid.UUID {
	c := NewCard("Test Walker", owner)
	c.TypeLine = "Legendary Planeswalker — Test"
	c.Controller = owner
	c.Counters = map[string]int{CounterLoyalty: loyalty}
	g.Battlefield.PushTop(c)
	g.layerVersion.Add(1)
	g.RecomputeLayersIfStaleLocked()
	return c.InstanceID
}

// TestDealtDamageThisGameOutlivesTheTurnAndNotTheObject pins the record:
// damage to a player and to a planeswalker is kept across the turn boundary
// (the turn tally is not), each recipient once; and the object that moves
// becomes a new object with no memory of the old one (CR 400.7), while the
// old object's ref still reads its record (CR 608.2h).
func TestDealtDamageThisGameOutlivesTheTurnAndNotTheObject(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	other := opp
	src := uuid.New()
	var walker, creature uuid.UUID
	g.WithWriteLock(func() {
		pushPrintedKeywordCreature(g, src, me.ID, me.ID, 2, 3)
		walker = pushTestPlaneswalker(g, other.ID, 5)
		creature = uuid.New()
		pushPrintedKeywordCreature(g, creature, other.ID, other.ID, 5, 5)
		for _, target := range []uuid.UUID{opp.ID, opp.ID, walker, creature} {
			var err error
			if g.playerByIDLocked(target) != nil {
				err = g.DealDamageToPlayerForEffect(src, target, 1)
			} else {
				err = g.DealDamageToCreatureForEffect(src, target, 1)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		g.Turn.Seq++
		g.TurnTally = TurnTally{}
	})
	ref, ok := g.PermanentRefForEffect(src)
	if !ok {
		t.Fatal("no ref for the source")
	}
	players, walkers := g.DealtDamageThisGameForEffect(ref)
	if len(players) != 1 || players[0] != opp.ID {
		t.Errorf("players dealt damage this game = %v, want [%v] once", players, opp.ID)
	}
	if len(walkers) != 1 || walkers[0] != walker {
		t.Errorf("planeswalkers dealt damage this game = %v, want [%v] (the creature is not one)", walkers, walker)
	}

	_, restored := roundTrip(t, g)
	if p, w := restored.DealtDamageThisGameForEffect(ref); len(p) != 1 || len(w) != 1 {
		t.Errorf("after a snapshot round trip: players %v, planeswalkers %v, want one of each", p, w)
	}

	bf, gy := ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}
	if err := g.MoveCardByID(bf, gy, src); err != nil {
		t.Fatal(err)
	}
	if p, _ := g.DealtDamageThisGameForEffect(ref); len(p) != 1 {
		t.Errorf("the departed object's record reads %v, want its one player (CR 608.2h)", p)
	}
	if err := g.MoveCardByID(gy, bf, src); err != nil {
		t.Fatal(err)
	}
	ref2, _ := g.PermanentRefForEffect(src)
	if p, w := g.DealtDamageThisGameForEffect(ref2); len(p) != 0 || len(w) != 0 {
		t.Errorf("the returned object has dealt damage to players %v, planeswalkers %v, want none (CR 400.7)", p, w)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, other.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	if p, _ := g.DealtDamageThisGameForEffect(ref2); len(p) != 1 || p[0] != other.ID {
		t.Errorf("the new object's own record = %v, want [%v]", p, other.ID)
	}

	if err := g.MoveCardByID(bf, ZoneRef{Kind: ZoneHand, Owner: other.ID}, walker); err != nil {
		t.Fatal(err)
	}
	if _, w := g.DealtDamageThisGameForEffect(ref); len(w) != 0 {
		t.Errorf("a planeswalker that left still reads as damaged: %v", w)
	}
}
