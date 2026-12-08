package game

import "testing"

// adventure_status_test.go — S82 GAP9 seam S9-22 (#6479): CR 715.3d's
// permission is the "on an adventure" status, and it can change hands.

func TestAResolvedAdventureIsOnAnAdventureAndCanBeHandedOver(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	toMainPhase(t, g)
	id := handWithAdventure(t, g, me)
	if err := g.CastSpell(me.ID, id, CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast the Adventure half: %v", err)
	}
	passPriorityUntilResolvedForTest(t, g, id)

	holder, ok := g.OnAnAdventureLocked(id)
	if !ok || holder != me.ID {
		t.Fatalf("on an adventure %v for %s, want for its caster", ok, holder)
	}
	if perm := adventureGrantFor(g, id); !perm.OnAdventure {
		t.Error("CR 715.3d's grant is not marked OnAdventure")
	}

	g.WithWriteLock(func() {
		if !g.MoveAdventureToPlayerForEffect(id, opp.ID) {
			t.Error("the move found nothing to hand over")
		}
	})
	if holder, _ = g.OnAnAdventureLocked(id); holder != opp.ID {
		t.Fatalf("after the move it is on an adventure for %s, want the new holder", holder)
	}
	for _, p := range me.CastPermissions {
		if p.OnAdventure {
			t.Error("the previous holder kept an on-an-adventure permission")
		}
	}
	// Faces and duration travel with it: still the creature only.
	var moved *CastPermission
	for i := range opp.CastPermissions {
		if opp.CastPermissions[i].OnAdventure {
			moved = &opp.CastPermissions[i]
		}
	}
	if moved == nil {
		t.Fatal("the new holder has no permission")
	}
	if face, ok := moved.NamedFace(); !ok || face != 0 {
		t.Errorf("faces %v, want the creature", moved.Faces)
	}

	// Once the card leaves exile it is on no adventure.
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneExile}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, id); err != nil {
		t.Fatalf("move: %v", err)
	}
	if _, ok := g.OnAnAdventureLocked(id); ok {
		t.Error("a card that left exile is still on an adventure")
	}
}
