package game

import (
	"testing"

	"github.com/google/uuid"
)

// next_damage_instead_test.go — S82: ModNextDamageInstead, "the next time
// damage would be dealt to target creature this turn, <body> instead"
// (Kill-Suit Cultist).

// nextDamageInsteadRan counts the test body's runs and the damage each
// was owed.
var nextDamageInsteadRan []int

var nextDamageInsteadTestBody = DelayedBody("test/next-damage-instead", func(_ *Game, _ *StackItem, p EffectParams) error {
	nextDamageInsteadRan = append(nextDamageInsteadRan, p.Amount)
	return nil
})

func registerNextDamageInstead(t *testing.T, g *Game, target uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if !g.NextDamageInsteadThisTurnForEffect(uuid.Nil, g.Seats[0].ID, target, nextDamageInsteadTestBody, "test") {
			t.Fatal("no record registered")
		}
	})
}

// The next damage is not dealt and the body runs once with the amount;
// the damage after it is dealt.
func TestNextDamageInsteadReplacesOnce(t *testing.T) {
	nextDamageInsteadRan = nil
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushToughCreature(g, me, "Src")
	victim := pushToughCreature(g, opp, "Victim")
	registerNextDamageInstead(t, g, victim)
	dealToCreature(t, g, src, victim, 3)
	g.RunStateChecksForTest()
	if got := damageOn(g, victim); got != 0 {
		t.Errorf("victim has %d damage, want 0", got)
	}
	if len(nextDamageInsteadRan) != 1 || nextDamageInsteadRan[0] != 3 {
		t.Fatalf("body runs %v, want one with 3", nextDamageInsteadRan)
	}
	dealToCreature(t, g, src, victim, 2)
	g.RunStateChecksForTest()
	if got := damageOn(g, victim); got != 2 {
		t.Errorf("victim has %d damage after the record was spent, want 2", got)
	}
	if len(nextDamageInsteadRan) != 1 {
		t.Errorf("body ran again: %v", nextDamageInsteadRan)
	}
}

// Damage to something else, and 0 damage, leave the record alone.
func TestNextDamageInsteadIgnoresOtherDamage(t *testing.T) {
	nextDamageInsteadRan = nil
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushToughCreature(g, me, "Src")
	victim := pushToughCreature(g, opp, "Victim")
	other := pushToughCreature(g, opp, "Other")
	registerNextDamageInstead(t, g, victim)
	dealToCreature(t, g, src, other, 2)
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(src, opp.ID, 2) })
	g.RunStateChecksForTest()
	if got := damageOn(g, other); got != 2 || len(nextDamageInsteadRan) != 0 {
		t.Errorf("other has %d damage, body runs %v", got, nextDamageInsteadRan)
	}
}

func TestNextDamageInsteadRefusals(t *testing.T) {
	g := newActiveGame(t)
	opp := g.Seats[1]
	victim := pushToughCreature(g, opp, "Victim")
	g.WithWriteLock(func() {
		if g.NextDamageInsteadThisTurnForEffect(uuid.Nil, g.Seats[0].ID, victim, BodyRef{}, "x") {
			t.Error("registered with no body")
		}
		if g.NextDamageInsteadThisTurnForEffect(uuid.Nil, g.Seats[0].ID, opp.ID, nextDamageInsteadTestBody, "x") {
			t.Error("registered on a player")
		}
	})
	for _, m := range []Mod{
		{Kind: ModNextDamageInstead},
		{Kind: ModNextDamageInstead, Then: "nope"},
		{Kind: ModNextDamageInstead, Then: nextDamageInsteadTestBody.key, Amount: 1},
	} {
		if nextDamageInsteadModProblem(m) == "" {
			t.Errorf("%+v passes", m)
		}
	}
}
