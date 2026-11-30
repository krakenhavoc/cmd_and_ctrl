package game

import (
	"testing"

	"github.com/google/uuid"
)

// budgeted_shields_test.go — S82 (#5458): the charged shield over "you
// and/or permanents you control" from any source (CR 615.7, Divine
// Deflection) and the counter-spending damage replacement (CR 614.1a, Soul
// Echo). The per-source budget static (CR 615.10, Cover of Winter) needs a
// catalog row and is driven in the card tests.

// youAndYoursShield registers a charged shield of `n` on `me` and every
// permanent they control, from any source.
func youAndYoursShield(t *testing.T, g *Game, me *Player, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if !g.PreventDamageFromSourceThisTurnForEffect(DamageShield{
			Controller: me.ID, ProtectPlayer: me.ID,
			ProtectTypes: []string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"},
			Amount:       n, Label: "Divine Deflection",
		}) {
			t.Fatal("no shield")
		}
	})
}

// CR 615.7: one charge shared by you and your permanents, from any
// source: 2 to you is prevented, then 1 of 2 to your creature, then
// nothing.
func TestCR6157ChargeSharedByYouAndYourPermanentsFromAnySource(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	b := pushColouredCreature(g, opp, "Shocker", []string{"R"})
	bear := pushToughCreature(g, me, "Bear")
	youAndYoursShield(t, g, me, 3)
	life := lifeOf(g, me.ID)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(a, me.ID, 2) })
	if lifeOf(g, me.ID) != life {
		t.Fatalf("life %d, want %d: the shield prevents damage to you", lifeOf(g, me.ID), life)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(b, bear, 2) })
	if damageOn(g, bear) != 1 {
		t.Fatalf("Bear has %d damage, want 1: one point of charge was left", damageOn(g, bear))
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(a, me.ID, 2) })
	if lifeOf(g, me.ID) != life-2 {
		t.Fatalf("life %d, want %d: the charge is spent", lifeOf(g, me.ID), life-2)
	}
}

// CR 615.7: an opponent's permanent is not protected, and one instance's
// damage to you and your creature beyond the charge is divided by you.
func TestCR6157YouAndYoursShieldIsDividedByYou(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	bear := pushToughCreature(g, me, "Bear")
	theirs := pushToughCreature(g, opp, "Theirs")
	youAndYoursShield(t, g, me, 2)
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(src, theirs, 2) })
	if damageOn(g, theirs) != 2 {
		t.Fatalf("an opponent's creature took %d, want 2: it is not protected", damageOn(g, theirs))
	}
	life := lifeOf(g, me.ID)
	g.WithWriteLock(func() {
		if err := g.DealDamageEachKeyedForEffect(src, []uuid.UUID{me.ID, bear}, 2, probeTail()); err != nil {
			t.Fatal(err)
		}
	})
	c := openDivideShield(g)
	if c == nil || c.Chooser != me.ID || len(c.DivideShield.Entries) != 2 {
		t.Fatalf("divide prompt %+v, want me dividing between me and the Bear", c)
	}
	if err := g.ResolveDivideShield(c.ID, me.ID, shareFor(c, map[uuid.UUID]int{bear: 2})); err != nil {
		t.Fatal(err)
	}
	if damageOn(g, bear) != 0 || lifeOf(g, me.ID) != life-2 {
		t.Fatalf("Bear %d damage, life %d: want 0 and %d", damageOn(g, bear), lifeOf(g, me.ID), life-2)
	}
}

// A charged shield with no source protecting one player alone is still
// ModPreventDamage's: the from-source kind refuses it.
func TestChargedFromSourceShieldWithNoSourceNeedsYourPermanents(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		if g.PreventDamageFromSourceThisTurnForEffect(DamageShield{Controller: me.ID, ProtectPlayer: me.ID, Amount: 3}) {
			t.Fatal("a charged shield on one player with no source was registered as preventFromSource")
		}
	})
	if p := fromSourceModProblem(Mod{Kind: ModPreventFromSource, Amount: 2, Player: me.ID}); p == "" {
		t.Fatal("restore accepts a charged preventFromSource on one player with no source")
	}
	if p := fromSourceModProblem(Mod{Kind: ModPreventFromSource, Amount: 2, Player: me.ID, Types: []string{"creature"}}); p != "" {
		t.Fatalf("restore refuses you and your creatures: %s", p)
	}
}

// echoPermanent puts a permanent with `n` echo counters under me.
func echoPermanent(g *Game, me *Player, n int) uuid.UUID {
	id := pushColouredCreature(g, me, "Soul Echo", []string{"W"})
	findBattlefieldCard(g, id).Counters = map[string]int{"echo": n}
	return id
}

// CR 614.1a: each 1 damage to you removes a counter instead, while one is
// left; the rest is dealt. A table holding it is a restore point.
func TestCR6141aDamageToYouRemovesCountersInstead(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	echo := echoPermanent(g, me, 3)
	g.WithWriteLock(func() {
		if !g.DamageRemovesCountersForEffect(echo, me.ID, me.ID, echo, "echo", g.UntilYourNextUpkeepDuration(me.ID), "Soul Echo") {
			t.Fatal("no record")
		}
	})
	g = strictRestore(t, g)
	me = g.Seats[0]
	life := lifeOf(g, me.ID)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, me.ID, 2) })
	if lifeOf(g, me.ID) != life || findBattlefieldCard(g, echo).Counters["echo"] != 1 {
		t.Fatalf("life %d (want %d), counters %d (want 1)", lifeOf(g, me.ID), life, findBattlefieldCard(g, echo).Counters["echo"])
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, me.ID, 3) })
	if lifeOf(g, me.ID) != life-2 || findBattlefieldCard(g, echo).Counters["echo"] != 0 {
		t.Fatalf("life %d (want %d): one counter was left, the rest is dealt", lifeOf(g, me.ID), life-2)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, me.ID, 1) })
	if lifeOf(g, me.ID) != life-3 {
		t.Fatalf("life %d, want %d: with no counters the damage is dealt", lifeOf(g, me.ID), life-3)
	}
}

// It is a replacement, not prevention: damage that can't be prevented is
// still replaced (CR 615.12 reaches only prevention). Damage to another
// player or a creature is not.
func TestDamageRemovesCountersReplacesUnpreventableDamageOnlyToYou(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	bear := pushToughCreature(g, me, "Bear")
	echo := echoPermanent(g, me, 5)
	g.WithWriteLock(func() {
		g.DamageCantBePreventedThisTurnForEffect(uuid.Nil, "Skullcrack")
		g.DamageRemovesCountersForEffect(echo, me.ID, me.ID, echo, "echo", g.UntilYourNextUpkeepDuration(me.ID), "Soul Echo")
	})
	life, theirs := lifeOf(g, me.ID), lifeOf(g, opp.ID)
	g.WithWriteLock(func() {
		_ = g.DealDamageToPlayerForEffect(src, me.ID, 2)
		_ = g.DealDamageToPlayerForEffect(src, opp.ID, 2)
		_ = g.DealDamageToCreatureForEffect(src, bear, 2)
	})
	if lifeOf(g, me.ID) != life || findBattlefieldCard(g, echo).Counters["echo"] != 3 {
		t.Fatalf("life %d (want %d), counters %d (want 3)", lifeOf(g, me.ID), life, findBattlefieldCard(g, echo).Counters["echo"])
	}
	if lifeOf(g, opp.ID) != theirs-2 || damageOn(g, bear) != 2 {
		t.Fatal("damage to another player or to a creature was replaced")
	}
}

// Restore refuses a damageRemovesCounters record that names no permanent.
func TestDamageRemovesCountersModProblem(t *testing.T) {
	if damageRemovesCountersModProblem(Mod{Kind: ModDamageRemovesCounters, Player: uuid.New(), Text: "echo"}) == "" {
		t.Fatal("a record with no permanent is accepted")
	}
	if damageRemovesCountersModProblem(Mod{Kind: ModDamageRemovesCounters, Player: uuid.New(), Text: "echo",
		Objects: []ObjectRef{{ID: uuid.New()}}}) != "" {
		t.Fatal("a sound record is refused")
	}
}
