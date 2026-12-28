package game

import (
	"testing"

	"github.com/google/uuid"
)

// several_shields_test.go — #9708, CR 615.7: charged shields that meet the
// same damage instance are divided one after another, each over what the
// divisions before it left.

// shieldPlayer gives p a "prevent the next `n` damage" shield.
func shieldPlayer(t *testing.T, g *Game, p *Player, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if !g.PreventNextDamageThisTurnForEffect(uuid.Nil, p.ID, n, false, "Healing Salve") {
			t.Fatal("no shield")
		}
	})
}

// attackShields is seat 0's two 3/3s attacking seat 1 behind the shields,
// at the combat damage step. What setup registers is offered first by a CR
// 616 prompt.
func attackShields(t *testing.T, setup func(g *Game, def *Player), charges ...int) (g *Game, a, b uuid.UUID) {
	t.Helper()
	g = newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	a, b = pushKeywordCreature(t, g, atk, 3, 3), pushKeywordCreature(t, g, atk, 3, 3)
	if setup != nil {
		setup(g, def)
	}
	for _, n := range charges {
		shieldPlayer(t, g, def, n)
	}
	advanceIntoStep(t, g, StepDeclareAttackers)
	for _, id := range []uuid.UUID{a, b} {
		if err := g.DeclareAttacker(id, def.ID); err != nil {
			t.Fatal(err)
		}
	}
	advanceIntoStep(t, g, StepCombatDamage)
	return g, a, b
}

// answerShields gives every divide_shield prompt the engine's order and
// every CR 616 prompt the order offered. It returns how many divisions were
// asked.
func answerShields(t *testing.T, g *Game) int {
	t.Helper()
	for asked := 0; ; {
		if c := openDivideShield(g); c != nil {
			asked++
			if err := g.ResolveDivideShield(c.ID, c.Chooser, DefaultShieldDivision(c.DivideShield)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		c := openReplacementOrder(g)
		if c == nil {
			return asked
		}
		if err := g.ResolveReplacementOrder(c.ID, c.Chooser, c.ReplacementEffectIDs); err != nil {
			t.Fatal(err)
		}
	}
}

// Two 3-point shields stop 3 + 3, and the second has nothing to ask.
func TestTwoShieldsStopTwoAttackers(t *testing.T) {
	g, _, _ := attackShields(t, nil, 3, 3)
	def := g.Seats[1]
	start := lifeOf(g, def.ID)
	if asked := answerShields(t, g); asked != 1 {
		t.Errorf("asked %d times, want once", asked)
	}
	if got := lifeOf(g, def.ID); got != start {
		t.Errorf("life %d, want %d", got, start)
	}
}

// The second prompt offers what the first division left, after a restore
// between the two as well, and the two divisions both hold.
func TestTheSecondShieldIsOfferedWhatTheFirstLeft(t *testing.T) {
	g, a, b := attackShields(t, nil, 2, 2)
	def := g.Seats[1]
	start := lifeOf(g, def.ID)
	first := openDivideShield(g)
	if first == nil {
		t.Fatal("no first prompt")
	}
	if err := g.ResolveDivideShield(first.ID, def.ID, shareFor(first, map[uuid.UUID]int{a: 2})); err != nil {
		t.Fatal(err)
	}
	for name, g := range map[string]*Game{"live": g, "restored": strictRestore(t, g)} {
		second := openDivideShield(g)
		if second == nil {
			t.Fatalf("%s: no second prompt", name)
		}
		left := map[uuid.UUID]int{}
		for _, en := range second.DivideShield.Entries {
			left[en.Source] = en.Amount
		}
		if left[a] != 1 || left[b] != 3 {
			t.Errorf("%s: offered %d and %d, want 1 and 3", name, left[a], left[b])
		}
		if err := g.ResolveDivideShield(second.ID, def.ID, shareFor(second, map[uuid.UUID]int{a: 2})); err == nil {
			t.Errorf("%s: 2 more of the 1 left was accepted", name)
		}
		if err := g.ResolveDivideShield(second.ID, def.ID, shareFor(second, map[uuid.UUID]int{b: 2})); err != nil {
			t.Fatal(err)
		}
		answerShields(t, g)
		if got := lifeOf(g, def.ID); got != start-2 {
			t.Errorf("%s: life %d, want %d (6 dealt, 4 prevented)", name, got, start-2)
		}
	}
}

// A shield that is still to come survives a restore: the reduction is
// worked out when it is asked about, from the divisions the save holds.
func TestAShieldAfterARestoredPromptIsReduced(t *testing.T) {
	g, a, _ := attackShields(t, nil, 3, 3)
	def := g.Seats[1]
	r := strictRestore(t, g)
	start := lifeOf(r, def.ID)
	c := openDivideShield(r)
	if err := r.ResolveDivideShield(c.ID, def.ID, shareFor(c, map[uuid.UUID]int{a: 3})); err != nil {
		t.Fatal(err)
	}
	if asked := answerShields(t, r); asked != 0 {
		t.Errorf("asked %d more times, want none", asked)
	}
	if got := lifeOf(r, def.ID); got != start {
		t.Errorf("life %d, want %d", got, start)
	}
}

// One shield covers me and my creatures, the other only me. The engine's
// order spends the wide one on the creature, which the narrow one can't
// help.
func TestAWideShieldIsSpentWhereANarrowOneCannotBe(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushColouredCreature(g, opp, "Pyromancer", []string{"R"})
	bear := pushToughCreature(g, me, "Bear")
	refractionTrap(t, g, me, src, 2)
	shieldPlayer(t, g, me, 2)
	start := lifeOf(g, me.ID)
	g.WithWriteLock(func() {
		if err := g.DealDamageEachKeyedForEffect(src, []uuid.UUID{me.ID, bear}, 2, probeTail()); err != nil {
			t.Fatal(err)
		}
	})
	if asked := answerShields(t, g); asked != 1 {
		t.Errorf("asked %d times, want once", asked)
	}
	if l, d := lifeOf(g, me.ID), damageOn(g, bear); l != start || d != 0 {
		t.Errorf("life %d (want %d), bear %d (want 0)", l, start, d)
	}
}

// A charged redirection beside a charged prevention shares the damage the
// same way: all 6 is taken off the player, 3 of it onto the creature.
func TestARedirectionBesideAPreventionSharesTheDamage(t *testing.T) {
	var wall uuid.UUID
	g, _, _ := attackShields(t, func(g *Game, def *Player) {
		wall = pushKeywordCreature(t, g, def, 0, 20)
		g.WithWriteLock(func() {
			if !g.RedirectDamageThisTurnForEffect(DamageRedirection{Controller: def.ID, ProtectPlayer: def.ID, Amount: 3, To: wall, Label: "Harm's Way"}) {
				t.Fatal("no redirection")
			}
		})
	}, 3)
	def := g.Seats[1]
	start := lifeOf(g, def.ID)
	answerShields(t, g)
	if l, d := lifeOf(g, def.ID), markedOn(g, wall); l != start || d != 3 {
		t.Errorf("life %d (want %d), wall %d (want 3)", l, start, d)
	}
}

// A doubler that applies first makes each event larger than it was opened,
// so both charges are used in full: 12 is dealt and 3 + 5 is prevented. The
// second shield needs only 3 for what the first left, and its other 2 go
// to the event the first shield did not wholly stop.
func TestTwoShieldsUnderADamageDoublerSpendTheirWholeCharge(t *testing.T) {
	g, _, _ := attackShields(t, func(g *Game, def *Player) {
		multiplier(t, g, DamageMultiplier{Controller: def.ID, Factor: 2, Label: "Furnace of Rath"})
	}, 3, 5)
	def := g.Seats[1]
	start := lifeOf(g, def.ID)
	answerShields(t, g)
	if got := lifeOf(g, def.ID); got != start-4 {
		t.Errorf("life %d, want %d (12 dealt, 8 prevented)", got, start-4)
	}
}
