package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// damage_choice_departure_test.go — #9502: a combat damage prompt that is
// open as a player leaves the game asks only about what is left, and closes
// when nothing is (CR 510.1, CR 800.4a).

// damageTable is a three-seat game: Ana (active), Bo and Cy.
func damageTable(t *testing.T) (g *Game, ana, bo, cy *Player) {
	t.Helper()
	g = newActiveGameWithSeats(t, 3)
	return g, g.Seats[0], g.Seats[1], g.Seats[2]
}

// lend gives `owner`'s creature to `controller` outright, as a creature put
// onto the battlefield under somebody else's control is.
func lend(g *Game, id uuid.UUID, owner, controller *Player) {
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, id)
		c.Owner, c.Controller, c.BaseController = owner.ID, controller.ID, controller.ID
	})
}

// toDamage attacks as `attacks` says (attacker, target, ...), blocks as
// `blocks` says and stops in the damage step.
func toDamage(t *testing.T, g *Game, attacks, blocks []uuid.UUID) {
	t.Helper()
	advanceIntoStep(t, g, StepDeclareAttackers)
	for i := 0; i < len(attacks); i += 2 {
		if err := g.DeclareAttacker(attacks[i], attacks[i+1]); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	advanceIntoStep(t, g, StepDeclareBlockers)
	if len(blocks) > 0 {
		if err := block(t, g, blocks...); err != nil {
			t.Fatalf("DeclareBlockers: %v", err)
		}
	}
	advanceIntoStep(t, g, StepCombatDamage)
}

func leave(t *testing.T, g *Game, p *Player) {
	t.Helper()
	if err := g.Concede(p.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if g.State != StateActive {
		t.Fatalf("state %v after %s left, want the game to go on", g.State, p.Name)
	}
}

func onlyDamagePrompt(t *testing.T, g *Game) *PendingChoice {
	t.Helper()
	open := openDamageAssignments(g)
	if len(open) != 1 {
		t.Fatalf("%d damage prompts open, want 1", len(open))
	}
	return open[0]
}

func noDamagePrompt(t *testing.T, g *Game) {
	t.Helper()
	if open := openDamageAssignments(g); len(open) != 0 {
		t.Fatalf("damage prompt still open: %+v", *open[0].DamageAssignment)
	}
	if g.heldCombatDamage != nil {
		t.Error("the step's damage is still held with no prompt open")
	}
}

func wantIDs(t *testing.T, got []uuid.UUID, want ...uuid.UUID) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("prompt lists %d creatures, want %d", len(got), len(want))
	}
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Errorf("prompt does not list %s", id)
		}
	}
}

// The issue's table: Bo double-blocks a trampler and concedes with the
// damage prompt open.
func TestDamagePromptClosesWhenTheDefenderLeaves(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, ana, "Beast", 6, 6, "trample")
	b1 := pushCombatant(t, g, bo, "B1", 1, 1)
	b2 := pushCombatant(t, g, bo, "B2", 1, 1)
	toDamage(t, g, []uuid.UUID{beast, bo.ID}, []uuid.UUID{b1, beast, b2, beast})
	open := onlyDamagePrompt(t, g)
	before := g.Clone()
	life := cy.Life
	leave(t, g, bo)
	noDamagePrompt(t, g)
	// Undoing the concession brings the question back.
	back := onlyDamagePrompt(t, before)
	if back.ID != open.ID || before.heldCombatDamage == nil {
		t.Error("the restored game does not hold the step behind the same prompt")
	}
	wantIDs(t, back.DamageAssignment.BlockerIDs, b1, b2)
	if cy.Life != life {
		t.Errorf("Cy at %d, want %d: nobody attacked them", cy.Life, life)
	}
	advanceIntoStep(t, g, StepEndCombat)
}

// The rest of the step's damage is dealt as the prompt closes.
func TestDamagePromptClosingDealsTheRestOfTheStep(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, ana, "Beast", 6, 6)
	free := pushCombatant(t, g, ana, "Free", 3, 3)
	b1 := pushCombatant(t, g, bo, "B1", 1, 1)
	b2 := pushCombatant(t, g, bo, "B2", 1, 1)
	toDamage(t, g, []uuid.UUID{beast, bo.ID, free, cy.ID}, []uuid.UUID{b1, beast, b2, beast})
	life := cy.Life
	leave(t, g, bo)
	noDamagePrompt(t, g)
	if cy.Life != life-3 {
		t.Errorf("Cy at %d, want %d", cy.Life, life-3)
	}
}

func TestDamagePromptListsOnlyTheBlockersLeft(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, ana, "Beast", 6, 6, "trample")
	b1 := pushCombatant(t, g, bo, "B1", 1, 2)
	b2 := pushCombatant(t, g, bo, "B2", 1, 2)
	gone := pushCombatant(t, g, cy, "Cy's", 1, 2)
	lend(g, gone, cy, bo)
	toDamage(t, g, []uuid.UUID{beast, bo.ID}, []uuid.UUID{gone, beast, b1, beast, b2, beast})
	leave(t, g, cy)
	c := onlyDamagePrompt(t, g)
	f := c.DamageAssignment
	wantIDs(t, f.BlockerIDs, b1, b2)
	if c.Chooser != ana.ID || !f.AllowTrample || f.AttackerPower != 6 {
		t.Fatalf("chooser %s, frame %+v; want Ana dividing 6 with trample", c.Chooser, *f)
	}
	life := bo.Life
	if err := g.ResolveDamageAssignment(c.ID, ana.ID, []DamageAssignmentEntry{{BlockerID: b1, Amount: 2}, {BlockerID: b2, Amount: 2}}, 2); err != nil {
		t.Fatalf("ResolveDamageAssignment: %v", err)
	}
	if bo.Life != life-2 || findBattlefieldCard(g, b1) != nil || findBattlefieldCard(g, b2) != nil {
		t.Errorf("Bo at %d, want %d with both blockers dead", bo.Life, life-2)
	}
	noDamagePrompt(t, g)
}

// One blocker left is nothing to divide: it is dealt what a lone blocker
// is, and trample sends the rest on.
func TestDamagePromptClosesWithOneBlockerLeft(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, ana, "Beast", 6, 6, "trample")
	b1 := pushCombatant(t, g, bo, "B1", 1, 2)
	gone := pushCombatant(t, g, cy, "Cy's", 1, 2)
	lend(g, gone, cy, bo)
	toDamage(t, g, []uuid.UUID{beast, bo.ID}, []uuid.UUID{gone, beast, b1, beast})
	life := bo.Life
	leave(t, g, cy)
	noDamagePrompt(t, g)
	if bo.Life != life-4 || findBattlefieldCard(g, b1) != nil {
		t.Errorf("Bo at %d, want %d with the blocker dead", bo.Life, life-4)
	}
}

// An attacker that left assigns nothing.
func TestDamagePromptClosesWhenTheAttackerLeaves(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, cy, "Cy's Beast", 6, 6, "trample")
	lend(g, beast, cy, ana)
	b1 := pushCombatant(t, g, bo, "B1", 0, 2)
	b2 := pushCombatant(t, g, bo, "B2", 0, 2)
	toDamage(t, g, []uuid.UUID{beast, bo.ID}, []uuid.UUID{b1, beast, b2, beast})
	life := bo.Life
	leave(t, g, cy)
	noDamagePrompt(t, g)
	if bo.Life != life || damageOn(g, b1) != 0 || damageOn(g, b2) != 0 {
		t.Error("a creature that left the game before assigning dealt damage")
	}
}

// A prompt that names nothing of the leaver's is the same prompt.
func TestDamagePromptOfAnotherFightIsLeftAlone(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	a, b := pushCombatant(t, g, ana, "A", 2, 2), pushCombatant(t, g, ana, "B", 2, 2)
	b1, b2 := pushCombatant(t, g, bo, "B1", 1, 1), pushCombatant(t, g, bo, "B2", 1, 1)
	c1, c2 := pushCombatant(t, g, cy, "C1", 1, 1), pushCombatant(t, g, cy, "C2", 1, 1)
	toDamage(t, g, []uuid.UUID{a, bo.ID, b, cy.ID}, []uuid.UUID{b1, a, b2, a, c1, b, c2, b})
	var want uuid.UUID
	for _, c := range openDamageAssignments(g) {
		if c.DamageAssignment.AttackerID == b {
			want = c.ID
		}
	}
	leave(t, g, bo)
	c := onlyDamagePrompt(t, g)
	if c.ID != want {
		t.Fatal("the prompt about Cy's blockers was asked again")
	}
	if damageOn(g, b) != 0 {
		t.Error("damage dealt with a prompt still open")
	}
	if err := g.ResolveDamageAssignment(c.ID, ana.ID, []DamageAssignmentEntry{{BlockerID: c1, Amount: 1}, {BlockerID: c2, Amount: 1}}, 0); err != nil {
		t.Fatal(err)
	}
	noDamagePrompt(t, g)
	if findBattlefieldCard(g, c1) != nil || findBattlefieldCard(g, c2) != nil {
		t.Error("the answered division was not dealt")
	}
}

// What it attacked has gone, its blockers have not: trample has nowhere to
// go, so the damage is divided among the blockers alone.
func TestDamagePromptDropsTrampleWithTheAttackedPlaneswalker(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, ana, "Beast", 6, 6, "trample")
	b1, b2 := pushCombatant(t, g, bo, "B1", 1, 1), pushCombatant(t, g, bo, "B2", 1, 1)
	pw := pushPlaneswalkerForTest(g, bo.ID, "Cy's Walker", 4)
	lend(g, pw, cy, bo)
	toDamage(t, g, []uuid.UUID{beast, pw}, []uuid.UUID{b1, beast, b2, beast})
	leave(t, g, cy)
	c := onlyDamagePrompt(t, g)
	wantIDs(t, c.DamageAssignment.BlockerIDs, b1, b2)
	if c.DamageAssignment.AllowTrample {
		t.Error("the prompt still offers damage to a planeswalker that left the game")
	}
}

// CR 510.1d: a blocker of several attackers.
func TestDividingBlockersPromptFollowsItsAttackers(t *testing.T) {
	withMultiBlockStatics(t)
	for _, tc := range []struct {
		name  string
		lent  int // how many of the three attackers are Cy's
		still int // creatures the prompt lists after, 0 = closed
	}{{"one of three", 1, 2}, {"two of three", 2, 0}, {"all", 3, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			g, ana, bo, cy := damageTable(t)
			wall := pushMultiBlocker(t, g, bo, "Wall", blockAnyOracle, 4, 9)
			var atks, attacks, blocks []uuid.UUID
			for i := range 3 {
				id := pushCombatant(t, g, ana, "Attacker", 1, 5)
				if i < tc.lent {
					lend(g, id, cy, ana)
				}
				atks = append(atks, id)
				attacks = append(attacks, id, bo.ID)
				blocks = append(blocks, wall, id)
			}
			toDamage(t, g, attacks, blocks)
			leave(t, g, cy)
			if tc.still > 0 {
				c := onlyDamagePrompt(t, g)
				if c.Chooser != bo.ID || !c.DamageAssignment.BlockerDivides {
					t.Fatal("the division is not the blocker's controller's")
				}
				wantIDs(t, c.DamageAssignment.BlockerIDs, atks[tc.lent:]...)
				return
			}
			noDamagePrompt(t, g)
			if tc.lent == 2 && damageOn(g, atks[2]) != 4 {
				t.Errorf("the attacker left took %d, want all 4", damageOn(g, atks[2]))
			}
		})
	}
}

// ADR 0224: with the banding creature gone the division goes back to the
// attacking player.
func TestDamagePromptGoesBackWhenTheBandingBlockerLeaves(t *testing.T) {
	g, ana, bo, cy := damageTable(t)
	beast := pushCombatant(t, g, ana, "Beast", 6, 6)
	hero := pushCombatant(t, g, cy, "Hero", 1, 1, KeywordBanding)
	lend(g, hero, cy, bo)
	b1, b2 := pushCombatant(t, g, bo, "B1", 1, 1), pushCombatant(t, g, bo, "B2", 1, 1)
	toDamage(t, g, []uuid.UUID{beast, bo.ID}, []uuid.UUID{hero, beast, b1, beast, b2, beast})
	if c := onlyDamagePrompt(t, g); c.Chooser != bo.ID {
		t.Fatal("setup: banding did not hand the division over")
	}
	leave(t, g, cy)
	c := onlyDamagePrompt(t, g)
	wantIDs(t, c.DamageAssignment.BlockerIDs, b1, b2)
	if c.Chooser != ana.ID || c.DamageAssignment.Banding {
		t.Error("the division is still the defending player's")
	}
}

// The two "you may assign it to a creature" cards, unblocked.
func TestDamagePromptOverTheDefendersCreaturesFollowsThem(t *testing.T) {
	withOrggHook(t)
	withAssignHooks(t)
	for name, oracle := range map[string]string{"Cunning Giant": giantOracle, "Butcher Orgg": orggOracle} {
		for _, defenderLeaves := range []bool{true, false} {
			g, ana, bo, cy := damageTable(t)
			atk := pushCombatant(t, g, ana, name, 6, 6)
			setAssignOracle(g, atk, oracle)
			bear := pushCombatant(t, g, bo, "Bear", 2, 2)
			lent := pushCombatant(t, g, cy, "Cy's", 2, 2)
			lend(g, lent, cy, bo)
			toDamage(t, g, []uuid.UUID{atk, bo.ID}, nil)
			wantIDs(t, onlyDamagePrompt(t, g).DamageAssignment.BlockerIDs, bear, lent)
			if defenderLeaves {
				life := cy.Life
				leave(t, g, bo)
				noDamagePrompt(t, g)
				if cy.Life != life {
					t.Errorf("%s: Cy at %d, want %d", name, cy.Life, life)
				}
				continue
			}
			leave(t, g, cy)
			wantIDs(t, onlyDamagePrompt(t, g).DamageAssignment.BlockerIDs, bear)
		}
	}
}

// An answered trample share whose attacker leaves before the step is dealt
// goes to the player it attacked, never to another seat.
func TestAnsweredTrampleStaysOnTheAttackedPlayer(t *testing.T) {
	for _, attacked := range []int{1, 2} {
		g := newActiveGameWithSeats(t, 4)
		ana, dee, target := g.Seats[0], g.Seats[3], g.Seats[attacked]
		beast := pushCombatant(t, g, dee, "Dee's Beast", 6, 6, "trample")
		lend(g, beast, dee, ana)
		other := pushCombatant(t, g, ana, "Other", 2, 2)
		b1, b2 := pushCombatant(t, g, target, "B1", 1, 1), pushCombatant(t, g, target, "B2", 1, 1)
		b3, b4 := pushCombatant(t, g, target, "B3", 1, 1), pushCombatant(t, g, target, "B4", 1, 1)
		toDamage(t, g, []uuid.UUID{beast, target.ID, other, target.ID}, []uuid.UUID{b1, beast, b2, beast, b3, other, b4, other})
		for _, c := range openDamageAssignments(g) {
			if c.DamageAssignment.AttackerID == beast {
				if err := g.ResolveDamageAssignment(c.ID, ana.ID, []DamageAssignmentEntry{{BlockerID: b1, Amount: 1}, {BlockerID: b2, Amount: 1}}, 4); err != nil {
					t.Fatal(err)
				}
			}
		}
		leave(t, g, dee)
		c := onlyDamagePrompt(t, g)
		if err := g.ResolveDamageAssignment(c.ID, ana.ID, []DamageAssignmentEntry{{BlockerID: b3, Amount: 1}, {BlockerID: b4, Amount: 1}}, 0); err != nil {
			t.Fatal(err)
		}
		for i := 1; i <= 2; i++ {
			want := 40
			if i == attacked {
				want = 36
			}
			if g.Seats[i].Life != want {
				t.Errorf("attacked seat %d: seat %d at %d, want %d", attacked, i, g.Seats[i].Life, want)
			}
		}
	}
}
