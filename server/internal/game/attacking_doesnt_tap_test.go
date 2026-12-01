package game

import (
	"testing"

	"github.com/google/uuid"
)

// attacking_doesnt_tap_test.go — S82 seam "attack-without-tapping"
// (#5458): ModAttackingDoesntTap, Johan's "attacking doesn't cause
// creatures you control to tap this combat if Johan is untapped"
// (CR 508.1f, 702.20b).

// noTapSetup puts an untapped "Johan" and two plain creatures under seat
// 0, moves to the beginning of combat and registers the record keyed to
// Johan. Returns Johan and the two creatures.
func noTapSetup(t *testing.T, g *Game) (johan, a, b uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	johan = pushPlainCreature(t, g, me, "Johan")
	a = pushPlainCreature(t, g, me, "Bear")
	b = pushPlainCreature(t, g, me, "Wolf")
	advanceIntoStep(t, g, StepBeginCombat)
	g.WithWriteLock(func() {
		if !g.AttackingDoesntTapThisCombatForEffect(johan, me.ID, johan, "Johan") {
			t.Fatal("no record written at the beginning of combat")
		}
	})
	return johan, a, b
}

// CR 508.1f, 702.20b: with the record live and its permanent untapped,
// declaring attackers taps none of the controller's creatures, and none of
// them gains vigilance.
func TestCR5081fAttackingDoesntTapCreaturesYouControl(t *testing.T) {
	g := newActiveGame(t)
	_, a, b := noTapSetup(t, g)
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(a, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if _, err := g.DeclareAttackers(declsAt(g.Seats[1].ID, b)); err != nil {
		t.Fatalf("DeclareAttackers: %v", err)
	}
	if findCard(g, a).Tapped || findCard(g, b).Tapped {
		t.Fatalf("attackers tapped (%v, %v), want neither", findCard(g, a).Tapped, findCard(g, b).Tapped)
	}
	if HasKeyword(findCard(g, a), "vigilance") {
		t.Fatal("the effect granted vigilance")
	}
}

// "If Johan is untapped": a tapped source covers nothing, so attacking
// taps as usual.
func TestAttackingTapsWhenTheSourceIsTapped(t *testing.T) {
	g := newActiveGame(t)
	johan, a, _ := noTapSetup(t, g)
	findCard(g, johan).Tapped = true
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(a, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if !findCard(g, a).Tapped {
		t.Fatal("an attacker stayed untapped while the source was tapped")
	}
}

// CR 400.7: a source that left the battlefield covers nothing.
func TestAttackingTapsWhenTheSourceIsGone(t *testing.T) {
	g := newActiveGame(t)
	johan, a, _ := noTapSetup(t, g)
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(johan); err != nil {
			t.Fatal("Johan not removed")
		}
	})
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(a, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if !findCard(g, a).Tapped {
		t.Fatal("an attacker stayed untapped with the source gone")
	}
}

// Only the record's player's creatures are covered.
func TestAttackingDoesntTapCoversOnlyThatPlayersCreatures(t *testing.T) {
	g := newActiveGame(t)
	_, a, _ := noTapSetup(t, g)
	theirs := pushPlainCreature(t, g, g.Seats[1], "Theirs")
	var mine, other bool
	g.WithWriteLock(func() {
		mine = g.AttackingDoesntTapForEffect(findCard(g, a))
		other = g.AttackingDoesntTapForEffect(findCard(g, theirs))
	})
	if !mine || other {
		t.Fatalf("covers mine %v (want true), theirs %v (want false)", mine, other)
	}
}

// CR 611.2b: outside a combat phase there is no combat to last through,
// so nothing is registered; and the record ends with the combat (CR 511.3).
func TestAttackingDoesntTapLastsThisCombatOnly(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	a := pushPlainCreature(t, g, me, "Bear")
	advanceIntoStep(t, g, StepPrecombatMain)
	g.WithWriteLock(func() {
		if g.AttackingDoesntTapThisCombatForEffect(uuid.Nil, me.ID, uuid.Nil, "Johan") {
			t.Fatal("a record was written outside combat")
		}
	})
	advanceIntoStep(t, g, StepBeginCombat)
	g.WithWriteLock(func() {
		if !g.AttackingDoesntTapThisCombatForEffect(uuid.Nil, me.ID, uuid.Nil, "Johan") {
			t.Fatal("no record in combat")
		}
	})
	advanceIntoStep(t, g, StepPostcombatMain)
	var covered bool
	g.WithWriteLock(func() { covered = g.AttackingDoesntTapForEffect(findCard(g, a)) })
	if covered {
		t.Fatal("the record outlived its combat")
	}
}

// Undoing a declaration (the attack-alone pass, a declined cost) untaps
// exactly what declaring tapped: an attacker the record kept untapped is
// not untapped twice, and a tapped one is.
func TestAttackTapsLockedMatchesTheUndo(t *testing.T) {
	g := newActiveGame(t)
	johan, a, _ := noTapSetup(t, g)
	var before, after bool
	g.WithWriteLock(func() { before = g.attackTapsLocked(findCard(g, a)) })
	findCard(g, johan).Tapped = true
	g.WithWriteLock(func() { after = g.attackTapsLocked(findCard(g, a)) })
	if before || !after {
		t.Fatalf("attackTapsLocked %v with Johan untapped (want false), %v tapped (want true)", before, after)
	}
}

// The record survives a save and restore.
func TestAttackingDoesntTapIsARestorePoint(t *testing.T) {
	g := newActiveGame(t)
	_, a, _ := noTapSetup(t, g)
	g = strictRestore(t, g)
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(a, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if findCard(g, a).Tapped {
		t.Fatal("the restored record did not keep the attacker untapped")
	}
}

// Registration's and restore's check refuses a record with no player or
// two permanents.
func TestAttackingDoesntTapModProblem(t *testing.T) {
	p := uuid.New()
	if s := attackingDoesntTapModProblem(Mod{Kind: ModAttackingDoesntTap}); s == "" {
		t.Fatal("a record with no player was accepted")
	}
	two := []ObjectRef{{ID: uuid.New()}, {ID: uuid.New()}}
	if s := attackingDoesntTapModProblem(Mod{Kind: ModAttackingDoesntTap, Player: p, Objects: two}); s == "" {
		t.Fatal("a record with two permanents was accepted")
	}
	if s := attackingDoesntTapModProblem(Mod{Kind: ModAttackingDoesntTap, Player: p, Objects: two[:1]}); s != "" {
		t.Fatalf("a sound record was refused: %s", s)
	}
}
