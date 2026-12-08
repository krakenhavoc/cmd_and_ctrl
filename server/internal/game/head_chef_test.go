package game

import (
	"encoding/json"
	"testing"
)

// head_chef_test.go — S82 seam S9-06 (#6479): the head chef, "like the
// monarch but you create a Food token rather than draw a card".

func makeHeadChef(t *testing.T, g *Game, p *Player) {
	t.Helper()
	var err error
	g.WithWriteLock(func() { err = g.BecomeHeadChefForEffect(p.ID) })
	if err != nil {
		t.Fatalf("BecomeHeadChefForEffect: %v", err)
	}
}

func headChefFoods(g *Game, p *Player) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.IsToken() && c.HasSubtype("Food") {
			n++
		}
	}
	return n
}

// Combat damage to the head chef makes the attacker's controller the head
// chef, on the stack; the monarch does not move with it.
func TestHeadChefPassesOnCombatDamage(t *testing.T) {
	g := newActiveGame(t)
	attacker, defender := g.Seats[0], g.Seats[1]
	makeHeadChef(t, g, defender)
	advanceIntoStep(t, g, StepDeclareAttackers)
	id := pushKeywordCreature(t, g, attacker, 3, 3)
	if err := g.DeclareAttacker(id, defender.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	advanceIntoStep(t, g, StepCombatDamage)
	if g.HeadChef != defender.ID {
		t.Fatalf("the head chef moved before the trigger resolved")
	}
	settleMonarchStack(t, g)
	if g.HeadChef != attacker.ID {
		t.Fatalf("head chef = %v, want the attacker", g.HeadChef)
	}
	if g.Monarch == attacker.ID {
		t.Fatal("the attacker became the monarch")
	}
}

// At the beginning of the head chef's own end step they create a Food; not
// on anyone else's.
func TestHeadChefCreatesAFoodAtTheirEndStep(t *testing.T) {
	g := newActiveGame(t)
	chef := g.Seats[0] // seat 0 takes the first turn
	makeHeadChef(t, g, chef)
	hand := chef.Hand.Size()
	advanceTo(t, g, StepEnd)
	settleMonarchStack(t, g)
	if got := headChefFoods(g, chef); got != 1 {
		t.Fatalf("the head chef has %d Foods after their end step, want 1", got)
	}
	if chef.Hand.Size() != hand {
		t.Fatal("the head chef drew a card")
	}
}

func TestHeadChefMakesNoFoodOnSomebodyElsesEndStep(t *testing.T) {
	g := newActiveGame(t)
	other := g.Seats[1] // seat 0 takes the first turn
	makeHeadChef(t, g, other)
	advanceTo(t, g, StepEnd)
	settleMonarchStack(t, g)
	if got := headChefFoods(g, other); got != 0 {
		t.Fatalf("the head chef made %d Foods on another player's end step", got)
	}
}

// One head chef at a time; becoming it again is no change.
func TestHeadChefIsOnePlayer(t *testing.T) {
	g := newActiveGame(t)
	a, b := g.Seats[0], g.Seats[1]
	makeHeadChef(t, g, a)
	from := len(g.Events)
	makeHeadChef(t, g, a)
	makeHeadChef(t, g, b)
	n := 0
	for _, ev := range g.Events[from:] {
		if ev.Kind == EventHeadChefChanged {
			n++
			if ev.Actor != b.ID || ev.Target != a.ID {
				t.Fatalf("change %+v, want %v from %v", ev, b.ID, a.ID)
			}
		}
	}
	if n != 1 || !g.IsHeadChefForEffect(b.ID) || g.IsHeadChefForEffect(a.ID) {
		t.Fatalf("%d changes; head chef %v, want one change to %v", n, g.HeadChef, b.ID)
	}
}

// A head chef who leaves the game passes it to the active player (the
// CR 725.4 mirror).
func TestHeadChefPassesToTheActivePlayerWhenItsHolderLeaves(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	attacker, chef := g.Seats[0], g.Seats[1]
	makeHeadChef(t, g, chef)
	chef.Life = 3
	attackUnblocked(t, g, attacker, chef.ID, 10, 0)
	settleMonarchStack(t, g)
	if !chef.Eliminated {
		t.Fatal("setup: the head chef survived")
	}
	if g.HeadChef != attacker.ID {
		t.Fatalf("head chef = %v, want the active player", g.HeadChef)
	}
}

// The head chef is carried by a clone and by a restore point.
func TestHeadChefSurvivesCloneAndSnapshot(t *testing.T) {
	g := newActiveGame(t)
	chef := g.Seats[1]
	makeHeadChef(t, g, chef)
	if c := g.Clone(); c.HeadChef != chef.ID {
		t.Fatalf("clone head chef = %v", c.HeadChef)
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatal(err)
	}
	if r.HeadChef != chef.ID {
		t.Fatalf("restored head chef = %v, want %v", r.HeadChef, chef.ID)
	}
}
