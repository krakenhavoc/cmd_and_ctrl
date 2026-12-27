package game

import (
	"testing"

	"github.com/google/uuid"
)

// leave_game_staged_attack_test.go: a player concedes while the active
// player is still declaring attackers one at a time. The declaration is one
// action (CR 508.1) and it goes on; it is not locked in by the departure.

func TestConcedeDoesNotLockInAnAttackDeclaration(t *testing.T) {
	g := newActiveGameWithSeats(t, 4)
	first := pushCombatant(t, g, g.Seats[0], "First", 2, 2)
	second := pushCombatant(t, g, g.Seats[0], "Second", 2, 2)
	advanceTo(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(first, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if got := findBattlefieldCard(g, first).AttackingTarget; got != g.Seats[1].ID {
		t.Errorf("the first attacker is attacking %v, want the player it was sent at", got)
	}
	if err := g.DeclareAttacker(second, g.Seats[1].ID); err != nil {
		t.Errorf("a bystander's concession closed the attack declaration: %v", err)
	}
}

func TestConcedeTakesBackAttacksStagedAtThePlayerWhoLeft(t *testing.T) {
	g := newActiveGameWithSeats(t, 4)
	attacker := pushCombatant(t, g, g.Seats[0], "Attacker", 2, 2)
	other := pushCombatant(t, g, g.Seats[0], "Other", 2, 2)
	advanceTo(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.DeclareAttacker(other, g.Seats[2].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if c := findBattlefieldCard(g, attacker); c.AttackingTarget != uuid.Nil || c.Tapped {
		t.Errorf("attacker: attacking=%v tapped=%v, want it back, untapped", c.AttackingTarget != uuid.Nil, c.Tapped)
	}
	if c := findBattlefieldCard(g, other); c.AttackingTarget != g.Seats[2].ID || !c.Tapped {
		t.Errorf("the attack at a player still in the game was taken back")
	}
	if err := g.DeclareAttacker(attacker, g.Seats[3].ID); err != nil {
		t.Errorf("declaring it again: %v", err)
	}
}

// The attacked planeswalker was stolen from the attacking player: the thief
// leaves, it comes home (CR 800.4a), and its owner's creature isn't
// attacking it.
func TestConcedeTakesBackAnAttackOnAWalkerThatComesHome(t *testing.T) {
	g := newActiveGameWithSeats(t, 4)
	attacker := pushCombatant(t, g, g.Seats[0], "Attacker", 3, 3)
	walker := pushPlaneswalkerForTest(g, g.Seats[0].ID, "Walker", 4)
	stealForTest(t, g, walker, g.Seats[1].ID)
	advanceTo(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, walker); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if c := findBattlefieldCard(g, walker); c == nil || c.Controller != g.Seats[0].ID {
		t.Fatal("setup: the planeswalker did not come home")
	}
	if c := findBattlefieldCard(g, attacker); c.AttackingTarget != uuid.Nil || c.Tapped {
		t.Errorf("attacker: attacking=%v tapped=%v, want it back, untapped", c.AttackingTarget != uuid.Nil, c.Tapped)
	}
}
