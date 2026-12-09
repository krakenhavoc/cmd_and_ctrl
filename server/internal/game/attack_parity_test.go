package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// attack_parity_test.go — S82 seam S11-07: "You can't attack with an odd
// number of creatures" (Rule with an Even Hand) at the CR 508.1 checkpoint
// and in the CR 508.1d reach, and UndeclareAttacker.

const testEvenHandOracle = "test-even-hand"

// withEvenHand gives seat `p` a face-up conspiracy saying "You can't attack
// with an odd number of creatures".
func withEvenHand(t *testing.T, g *Game, p *Player) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{testEvenHandOracle: {CantAttackWithOddNumber: true}})
	c := NewCard("Rule with an Even Hand", p.ID)
	c.TypeLine = "Conspiracy"
	c.OracleID = testEvenHandOracle
	g.WithWriteLock(func() {
		if p.Emblems == nil {
			p.Emblems = newZone(ZoneCommand, p.ID)
		}
		p.Emblems.PushTop(c)
	})
}

func attackingNow(g *Game, id uuid.UUID) bool {
	var on bool
	g.ReadSnapshot(func() {
		if c := findBattlefieldCard(g, id); c != nil {
			on = c.AttackingTarget != uuid.Nil
		}
	})
	return on
}

// Three staged attackers are refused at the pass; taking one back untaps it
// and the even declaration goes through. Zero attackers is even.
func TestEvenHandRefusesAnOddDeclarationUntilOneIsTakenBack(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	withEvenHand(t, g, me)
	a := pushCombatant(t, g, me, "A", 2, 2)
	b := pushCombatant(t, g, me, "B", 2, 2)
	c := pushCombatant(t, g, me, "C", 2, 2)
	advanceTo(t, g, StepDeclareAttackers)
	for _, id := range []uuid.UUID{a, b, c} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	err := g.PassPriority()
	var le *AttackLimitError
	if !errors.As(err, &le) || !le.EvenNumber || !errors.Is(err, ErrAttackLimit) {
		t.Fatalf("the pass over three attackers: got %v, want the even-number refusal", err)
	}
	if s := le.Sentence(me.ID); s != "You can't attack with an odd number of creatures (Rule with an Even Hand)." {
		t.Errorf("sentence %q", s)
	}
	if err := g.UndeclareAttacker(opp.ID, c); !errors.Is(err, ErrCardCallerMismatch) {
		t.Errorf("an opponent took my attacker back: %v", err)
	}
	if err := g.UndeclareAttacker(me.ID, c); err != nil {
		t.Fatalf("UndeclareAttacker: %v", err)
	}
	if attackingNow(g, c) || heldTapped(g, c) {
		t.Fatalf("the creature taken back is still attacking (%v) or tapped (%v)", attackingNow(g, c), heldTapped(g, c))
	}
	if err := g.UndeclareAttacker(me.ID, c); !errors.Is(err, ErrNotAttacking) {
		t.Errorf("taking back a creature that is not attacking: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the pass over two attackers: %v", err)
	}
	if !attackingNow(g, a) || !attackingNow(g, b) {
		t.Fatal("the even declaration lost an attacker")
	}
	if err := g.UndeclareAttacker(me.ID, a); !errors.Is(err, ErrAttackersAlreadyDeclared) {
		t.Errorf("taking back an attacker after the lock-in: %v", err)
	}
}

func heldTapped(g *Game, id uuid.UUID) bool {
	var tapped bool
	g.ReadSnapshot(func() {
		if c := findBattlefieldCard(g, id); c != nil {
			tapped = c.Tapped
		}
	})
	return tapped
}

// CR 508.1d: a goaded creature with no free companion obeys its requirement
// only by attacking alone, an odd declaration, so the even-number rule wins
// and attacking with nothing is legal; with a free companion the
// requirement is owed again.
func TestEvenHandLimitsTheRequirementReach(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	goaded := pushCombatant(t, g, me, "Goaded", 2, 2)
	g.WithWriteLock(func() { g.GoadForEffect(goaded, opp.ID) })
	withEvenHand(t, g, me)
	advanceTo(t, g, StepDeclareAttackers)
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		if e := g.attackRequirementsUnmetLocked(); e != nil {
			t.Errorf("a lone goaded creature is owed under the even-number rule: %v", e)
		}
		if e := g.AttackParityUnmetForEffect(); e != nil {
			t.Errorf("an empty declaration is odd: %v", e)
		}
	})
	g2 := newActiveGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	goaded2 := pushCombatant(t, g2, me2, "Goaded", 2, 2)
	pushCombatant(t, g2, me2, "Free", 2, 2)
	g2.WithWriteLock(func() { g2.GoadForEffect(goaded2, opp2.ID) })
	withEvenHand(t, g2, me2)
	advanceTo(t, g2, StepDeclareAttackers)
	g2.WithWriteLock(func() {
		g2.RecomputeLayersIfStaleLocked()
		if e := g2.attackRequirementsUnmetLocked(); e == nil {
			t.Error("a goaded creature with a free companion is not owed")
		}
	})
}
