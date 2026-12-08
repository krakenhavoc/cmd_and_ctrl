package game

import "testing"

// S9-15 (#6479): the foretell exile stamps its owner's turn count on the
// card; it survives a snapshot; a cast copies it onto the foretold spell, and
// "the number of turns you've begun since it was foretold" is the caster's
// count less the stamp. A hand cast carries no stamp and counts zero.
func TestForetellStampsTheTurnAndTheSpellCountsTurnsSince(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withForetellCard(t, "{1}{U}")
	advanceTo(t, g, StepPrecombatMain)
	begun := me.TurnsBegun
	if begun < 1 {
		t.Fatalf("TurnsBegun %d in my main phase, want at least 1", begun)
	}
	id := foretellIt(t, g, me)
	c := exiledCardByIDLocked(g, id)
	if c == nil || c.ForetoldOnTurnsBegun != begun {
		t.Fatalf("foretold card stamp: %+v, want %d", c, begun)
	}
	_, restored := roundTrip(t, g)
	if rc := exiledCardByIDLocked(restored, id); rc == nil || rc.ForetoldOnTurnsBegun != begun {
		t.Fatal("the stamp did not survive a snapshot round trip")
	}

	g.Turn.Seq++
	me.TurnsBegun += 3
	me.ManaPool.AddMana(ManaToken{Color: "C"}, ManaToken{Color: "U"})
	if err := g.CastSpell(me.ID, id, CastSpellParams{Strict: true, FromZone: "exile", AlternativeCost: AltCostKeyForetell}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	item := g.StackMeta[id]
	if item == nil || item.ForetoldOnTurnsBegun != begun {
		t.Fatalf("stack item stamp: %+v, want %d", item, begun)
	}
	if n := g.TurnsBegunSinceForetoldForEffect(item, me.ID); n != 3 {
		t.Errorf("turns begun since it was foretold: %d, want 3", n)
	}
	if n := g.TurnsBegunSinceForetoldForEffect(item, g.Seats[1].ID); n != 0 {
		t.Errorf("another player's count: %d, want 0", n)
	}
	if n := g.castCountsLocked(*g.spellCardOnStackLocked(id), item).TurnsBegunSinceForetold; n != 3 {
		t.Errorf("CastCounts.TurnsBegunSinceForetold: %d, want 3", n)
	}
	_, restored = roundTrip(t, g)
	if ri := restored.StackMeta[id]; ri == nil || ri.ForetoldOnTurnsBegun != begun {
		t.Error("the stack item's stamp did not survive a snapshot round trip")
	}

	hand := seedHandCard(me, "Saw It Coming", foretellOracle, "Instant", "{1}{U}{U}")
	me.ManaPool.AddMana(ManaToken{Color: "C"}, ManaToken{Color: "U"}, ManaToken{Color: "U"})
	if err := g.CastSpell(me.ID, hand.InstanceID, CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("hand cast: %v", err)
	}
	if hi := g.StackMeta[hand.InstanceID]; hi == nil || hi.ForetoldOnTurnsBegun != 0 || g.TurnsBegunSinceForetoldForEffect(hi, me.ID) != 0 {
		t.Errorf("a hand cast carries a foretell stamp: %+v", hi)
	}
}
