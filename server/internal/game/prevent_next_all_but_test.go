package game

import (
	"testing"

	"github.com/google/uuid"
)

// prevent_next_all_but_test.go — S82 (#5642): Forcefield's "The next time
// an unblocked creature of your choice would deal combat damage to you this
// turn, prevent all but 1 of that damage." Mod.AllBut on the next-damage
// shield (CR 615.8), its CR 609.7b zero case, the "unblocked" recheck
// (CR 615.9, 509.1h) and the unblocked-only source choice.

// allButShield registers a next-damage shield protecting `player` against
// `source`, preventing all but n of its damage.
func allButShield(t *testing.T, g *Game, player, source uuid.UUID, n int, combat bool, f *DamageSourceFilter) {
	t.Helper()
	g.WithWriteLock(func() {
		ref, zone, ok := g.DamageSourceRefLocked(source)
		if !ok {
			t.Fatal("source in no zone")
		}
		if !g.PreventNextDamageFromSourceForEffect(NextDamageShield{
			Controller: player, Source: ref, SourceZone: zone, ProtectPlayer: player,
			AllBut: n, CombatOnly: combat, SourceFilter: f, Label: "all-but shield",
		}) {
			t.Fatal("no shield registered")
		}
	})
}

// CR 615.8: the next instance from the source is reduced to N; the shield
// is spent by it, and the source's next instance is dealt in full.
func TestAllButShieldLetsNDamageThrough(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dragon := pushColouredCreature(g, opp, "Dragon", []string{"R"})
	allButShield(t, g, me.ID, dragon, 1, false, nil)
	if lost := hits(t, g, me.ID, 5, dragon); lost != 1 {
		t.Fatalf("lost %d, want 1: all but 1 of 5 prevented", lost)
	}
	g.WithWriteLock(func() { g.beginEventBatchLocked() })
	if len(g.ScopedEffects) != 0 {
		t.Fatalf("the spent shield outlived its instance: %+v", g.ScopedEffects)
	}
	if lost := hits(t, g, me.ID, 5, dragon); lost != 5 {
		t.Errorf("lost %d, want 5: the next instance is dealt normally", lost)
	}
}

// CR 609.7b: 1 damage against "all but 1" prevents nothing, so the shield
// is not applied and not used up; the next, larger instance meets it.
func TestAllButShieldThatWouldPreventNothingIsNotUsedUp(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dragon := pushColouredCreature(g, opp, "Dragon", []string{"R"})
	allButShield(t, g, me.ID, dragon, 1, false, nil)
	if lost := hits(t, g, me.ID, 1, dragon); lost != 1 {
		t.Fatalf("lost %d, want 1", lost)
	}
	g.WithWriteLock(func() { g.beginEventBatchLocked() })
	if len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Mods[0].SpentInstance != 0 {
		t.Fatalf("the shield was used up by damage it could not reduce: %+v", g.ScopedEffects)
	}
	if lost := hits(t, g, me.ID, 4, dragon); lost != 1 {
		t.Errorf("lost %d, want 1: the unspent shield meets the next instance", lost)
	}
}

// The combat-only kind: non-combat damage from the source passes it by.
func TestAllButCombatShieldIgnoresNoncombatDamage(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dragon := pushColouredCreature(g, opp, "Dragon", []string{"R"})
	allButShield(t, g, me.ID, dragon, 1, true, nil)
	if lost := hits(t, g, me.ID, 3, dragon); lost != 3 {
		t.Errorf("lost %d, want 3: noncombat damage is not combat damage", lost)
	}
}

// CR 615.9, 509.1h: "an unblocked creature" is rechecked as the damage
// would be dealt. An attacker that is unblocked meets the shield; the same
// shield on a creature that is not an unblocked attacker does nothing and
// is not used up.
func TestAllButShieldRechecksUnblocked(t *testing.T) {
	unblocked := &DamageSourceFilter{Combat: SourceCombatUnblocked}
	t.Run("unblocked", func(t *testing.T) {
		g := newActiveGame(t)
		attacker := pushCombatant(t, g, g.Seats[0], "Attacker", 4, 4)
		declareAttacks(t, g, attacker)
		g.WithWriteLock(func() {
			g.completeAllBlockDeclarationsLocked()
			g.commitBlockDeclarationLocked()
		})
		allButShield(t, g, g.Seats[1].ID, attacker, 1, false, unblocked)
		if lost := hits(t, g, g.Seats[1].ID, 4, attacker); lost != 1 {
			t.Fatalf("lost %d, want 1", lost)
		}
	})
	t.Run("not attacking", func(t *testing.T) {
		g := newActiveGame(t)
		bear := pushCombatant(t, g, g.Seats[0], "Bear", 4, 4)
		allButShield(t, g, g.Seats[1].ID, bear, 1, false, unblocked)
		if lost := hits(t, g, g.Seats[1].ID, 4, bear); lost != 4 {
			t.Fatalf("lost %d, want 4: the source is not an unblocked creature", lost)
		}
		if len(g.ScopedEffects) != 1 || g.ScopedEffects[0].Mods[0].SpentInstance != 0 {
			t.Error("a shield whose recheck failed was used up (CR 609.7b)")
		}
	})
}

// The choice offers only the unblocked attacking creatures (CR 509.1h), and
// the chosen one is what the shield pins.
func TestChooseSourceUnblockedOffersOnlyUnblockedCreatures(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := pushCombatant(t, g, me, "Attacker", 3, 3)
	idle := pushCombatant(t, g, me, "Idle", 3, 3)
	declareAttacks(t, g, attacker)
	g.WithWriteLock(func() {
		g.completeAllBlockDeclarationsLocked()
		g.commitBlockDeclarationLocked()
		queued, err := g.ChooseDamageSourceThenForEffect(ChooseSourcePrompt{
			Chooser: opp.ID, Queries: []PermanentQuery{creatureQuery}, Unblocked: true,
			Shield: &SourceShield{Next: &NextDamageShield{
				Controller: opp.ID, ProtectPlayer: opp.ID, AllBut: 1, CombatOnly: true,
				SourceFilter: &DamageSourceFilter{Combat: SourceCombatUnblocked}, Label: "Forcefield",
			}},
		})
		if err != nil || !queued {
			t.Fatalf("queued %v, err %v", queued, err)
		}
	})
	c := g.PendingChoices[0]
	if len(c.ChooseCards) != 1 || c.ChooseCards[0] != attacker {
		t.Fatalf("offered %v, want only the unblocked attacker (not %v)", c.ChooseCards, idle)
	}
	_, restored := roundTrip(t, g)
	rc := restored.PendingChoices[0]
	if err := restored.ResolveChooseSource(rc.ID, opp.ID, []uuid.UUID{attacker}); err != nil {
		t.Fatal(err)
	}
	if n := len(restored.ScopedEffects); n != 1 {
		t.Fatalf("%d records after the choice, want the shield", n)
	}
	m := restored.ScopedEffects[0].Mods[0]
	if m.Kind != ModPreventNextCombatFromSource || m.AllBut != 1 || len(m.SourceFilter) != 1 || m.Objects[0].ID != attacker {
		t.Errorf("shield %+v, want a combat next-damage shield, all but 1, unblocked, against the attacker", m)
	}
	_, again := roundTrip(t, restored)
	if got := again.ScopedEffects[0].Mods[0]; got.AllBut != 1 || len(got.SourceFilter) != 1 {
		t.Errorf("the record did not survive a restore: %+v", got)
	}
}

// With no unblocked creature, nothing is asked and no shield is made.
func TestChooseSourceUnblockedWithNoneMakesNoShield(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	pushCombatant(t, g, g.Seats[1], "Idle", 3, 3)
	g.WithWriteLock(func() {
		queued, err := g.ChooseDamageSourceThenForEffect(ChooseSourcePrompt{
			Chooser: me.ID, Queries: []PermanentQuery{creatureQuery}, Unblocked: true,
			Shield: &SourceShield{Next: &NextDamageShield{Controller: me.ID, ProtectPlayer: me.ID, AllBut: 1, CombatOnly: true}},
		})
		if err != nil || queued {
			t.Fatalf("queued %v, err %v; want nothing asked", queued, err)
		}
	})
	if len(g.ScopedEffects) != 0 {
		t.Errorf("a shield was made with no source chosen: %+v", g.ScopedEffects)
	}
}

// Registration and restore refuse AllBut where it means nothing.
func TestAllButIsRefusedOffTheNextDamageShield(t *testing.T) {
	src := []ObjectRef{{ID: uuid.New()}}
	for _, tc := range []struct {
		name string
		m    Mod
		bad  bool
	}{
		{"next, all but 1", Mod{Kind: ModPreventNextFromSource, Objects: src, AllBut: 1}, false},
		{"next, with an unblocked recheck", Mod{Kind: ModPreventNextCombatFromSource, Objects: src, AllBut: 1,
			SourceFilter: []DamageSourceFilter{{Combat: SourceCombatUnblocked}}}, false},
		{"negative", Mod{Kind: ModPreventNextFromSource, Objects: src, AllBut: -1}, true},
		{"beside half", Mod{Kind: ModPreventNextFromSource, Objects: src, AllBut: 1, Half: true}, true},
		{"an empty filter", Mod{Kind: ModPreventNextFromSource, Objects: src, SourceFilter: []DamageSourceFilter{{}}}, true},
		{"on preventFromSource", Mod{Kind: ModPreventFromSource, Objects: src, AllBut: 1}, true},
		{"on a multiplier", Mod{Kind: ModMultiplyDamage, AllBut: 1}, true},
	} {
		if got := nextFromSourceModProblem(tc.m) != ""; got != tc.bad {
			t.Errorf("%s: refused %v, want %v (%q)", tc.name, got, tc.bad, nextFromSourceModProblem(tc.m))
		}
	}
	g := newActiveGame(t)
	g.WithWriteLock(func() {
		if g.PreventNextDamageFromSourceForEffect(NextDamageShield{Source: src[0], ProtectPlayer: g.Seats[0].ID, AllBut: 1, Half: true}) {
			t.Error("registered a shield that is both half and all but 1")
		}
	})
}
