package game

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// team_declaration_control_test.go: #9440, "you choose which creatures
// attack / block" (Master Warcraft) under shared team turns. The active
// team has one combined attack and the defending team one combined block
// (CR 805.10b, 805.10d), so the declarer chooses for both players of each.
// Seats 0 and 1 attack, 2 and 3 defend.

func chosenTeamAttack(t *testing.T, declarer, mine, mates int, mod func(g *Game, mine, mates []uuid.UUID)) (*Game, []uuid.UUID, []uuid.UUID) {
	t.Helper()
	return teamAttackTable(t, mine, mates, func(g *Game, a, b []uuid.UUID) {
		chooseDeclarations(t, g, declarer, true, true, false)
		if mod != nil {
			mod(g, a, b)
		}
	})
}

// wantDecides checks who has priority and who makes that seat's decisions.
func wantDecides(t *testing.T, g *Game, when string, holder, decider int) {
	t.Helper()
	if g.Turn.Step != StepDeclareAttackers || g.Turn.PriorityHolder != holder {
		t.Fatalf("%s: %s with seat %d, want declare_attackers with seat %d", when, g.Turn.Step, g.Turn.PriorityHolder, holder)
	}
	if got := controllerOfSeat(g, holder); got != decider {
		t.Fatalf("%s: seat %d's declaration is made by seat %d, want seat %d", when, holder, got, decider)
	}
}

// An opponent chooses both teammates' attackers, then each teammate points
// their own, and the attack is announced once.
func TestTeamChosenAttackCoversBothTeammates(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		g, a, b := chosenTeamAttack(t, 2, 2, 2, func(g *Game, _, _ []uuid.UUID) { g.TurnOrderReversed = reversed })
		wantDecides(t, g, "as the step begins", 0, 2)
		if err := g.DeclareAttacker(b[0], g.Seats[2].ID); !errors.Is(err, ErrAttackersChosen) {
			t.Fatalf("the teammate attacking on their own: %v, want ErrAttackersChosen", err)
		}
		if _, err := g.DeclareAttackers(declsAt(g.Seats[2].ID, b...)); !errors.Is(err, ErrAttackersChosen) {
			t.Fatalf("the teammate attacking with everything: %v, want ErrAttackersChosen", err)
		}
		if err := g.DeclareAttacker(a[0], g.Seats[2].ID); err != nil {
			t.Fatal(err)
		}
		passFrom(t, g, 0)
		wantDecides(t, g, "after the first player's attackers are chosen", 1, 2)
		if err := g.DeclareAttacker(b[0], g.Seats[2].ID); err != nil {
			t.Fatal(err)
		}
		passFrom(t, g, 1)

		wantDecides(t, g, "the first player's targets", 0, 0)
		if err := g.DeclareAttacker(a[1], g.Seats[2].ID); !errors.Is(err, ErrAttackersChosen) {
			t.Errorf("the first player adding an attacker: %v, want ErrAttackersChosen", err)
		}
		if err := g.UndeclareAttacker(g.Seats[0].ID, a[0]); !errors.Is(err, ErrAttackersChosen) {
			t.Errorf("the first player taking a chosen attacker back: %v, want ErrAttackersChosen", err)
		}
		if err := g.DeclareAttacker(b[0], g.Seats[3].ID); !errors.Is(err, ErrAttackersChosen) {
			t.Errorf("the teammate re-pointing before their turn to: %v, want ErrAttackersChosen", err)
		}
		if err := g.DeclareAttacker(a[0], g.Seats[3].ID); err != nil {
			t.Fatalf("the first player's re-point: %v", err)
		}
		passFrom(t, g, 0)
		wantDecides(t, g, "the teammate's targets", 1, 1)
		wantAnnounced(t, g, "before the teammate's half")
		if err := g.DeclareAttacker(b[1], g.Seats[2].ID); !errors.Is(err, ErrAttackersChosen) {
			t.Errorf("the teammate adding an attacker: %v, want ErrAttackersChosen", err)
		}
		passFrom(t, g, 1)
		wantAnnounced(t, g, "after both", a[0], b[0])
		wantDecides(t, g, "after the attack", 0, 0)
		if got := handoffStage(g); got != AttackHandoffChosen {
			t.Errorf("handoff stage = %q", got)
		}
		if evs := declaredAttackEvents(g, a[0]); evs[0].Target != g.Seats[3].ID {
			t.Errorf("the first player's re-point was lost: %+v", evs)
		}
		wantRound(t, g, StepDeclareBlockers)
	}
}

// Choosing nothing for either ends the declaration for both.
func TestTeamChosenAttackCanBeNothing(t *testing.T) {
	g, a, b := chosenTeamAttack(t, 2, 1, 1, nil)
	passFrom(t, g, 0)
	wantDecides(t, g, "the teammate's attackers", 1, 2)
	passFrom(t, g, 1)
	wantDecides(t, g, "after no attack", 0, 0)
	for _, id := range []uuid.UUID{a[0], b[0]} {
		if err := g.DeclareAttacker(id, g.Seats[2].ID); !errors.Is(err, ErrAttackersChosen) {
			t.Errorf("attacking after none were chosen: %v, want ErrAttackersChosen", err)
		}
	}
	wantAnnounced(t, g, "after none were chosen")
}

// A player with nothing that could attack isn't asked about.
func TestTeamChosenAttackSkipsAPlayerWithNoCreature(t *testing.T) {
	g, _, b := chosenTeamAttack(t, 3, 0, 1, nil)
	wantDecides(t, g, "only the teammate can attack", 1, 3)
	if err := g.DeclareAttacker(b[0], g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	passFrom(t, g, 1)
	wantDecides(t, g, "the teammate's targets", 1, 1)
	passFrom(t, g, 1)
	wantAnnounced(t, g, "the teammate alone", b[0])
	wantDecides(t, g, "after the attack", 0, 0)

	g, a, _ := chosenTeamAttack(t, 3, 1, 0, nil)
	wantDecides(t, g, "only the first player can attack", 0, 3)
	attackAt(t, g, 2, a[0])
	passFrom(t, g, 0)
	wantDecides(t, g, "their targets", 0, 0)
	if _, err := g.DeclareAttackers(declsAt(g.Seats[3].ID, a[0])); err != nil {
		t.Fatal(err)
	}
	wantAnnounced(t, g, "the first player alone", a[0])

	g, _, _ = chosenTeamAttack(t, 3, 0, 0, nil)
	wantDecides(t, g, "nobody can attack", 0, 0)
	if got := handoffStage(g); got != AttackHandoffChosen {
		t.Errorf("handoff stage = %q, want it over at once", got)
	}
}

// Either active player may be the one choosing: they choose for both, and
// aren't asked to confirm their own free attacks a second time.
func TestAnActivePlayerChoosesForTheirTeammate(t *testing.T) {
	g, a, b := chosenTeamAttack(t, 0, 1, 1, nil)
	wantDecides(t, g, "their own attackers", 0, 0)
	attackAt(t, g, 2, a[0])
	passFrom(t, g, 0)
	wantDecides(t, g, "their teammate's attackers", 1, 0)
	attackAt(t, g, 2, b[0])
	passFrom(t, g, 1)
	wantDecides(t, g, "the teammate's targets", 1, 1)
	if _, err := g.DeclareAttackers(declsAt(g.Seats[3].ID, b[0])); err != nil {
		t.Fatal(err)
	}
	wantAnnounced(t, g, "first player chooses", a[0], b[0])
	wantDecides(t, g, "after the attack", 0, 0)

	g, a, b = chosenTeamAttack(t, 1, 1, 1, nil)
	wantDecides(t, g, "the first player's attackers", 0, 1)
	attackAt(t, g, 2, a[0])
	passFrom(t, g, 0)
	wantDecides(t, g, "the chooser's own attackers", 1, 1)
	attackAt(t, g, 2, b[0])
	passFrom(t, g, 1)
	wantDecides(t, g, "the first player's targets", 0, 0)
	passFrom(t, g, 0)
	wantAnnounced(t, g, "teammate chooses", a[0], b[0])

	// Choosing only their own attackers leaves nobody else a target to pick.
	g, _, b = chosenTeamAttack(t, 1, 1, 1, nil)
	passFrom(t, g, 0)
	attackAt(t, g, 2, b[0])
	passFrom(t, g, 1)
	wantAnnounced(t, g, "the chooser alone", b[0])
	wantDecides(t, g, "after the attack", 0, 0)
}

// Each player pays for their own creatures. A cost the second player
// declines sends only their part back when the first has paid, and the
// whole attack back when nothing was paid.
func TestTeamChosenAttackCosts(t *testing.T) {
	for _, paid := range []bool{true, false} {
		g, a, b := chosenTeamAttack(t, 2, 1, 2, nil)
		attackAt(t, g, 2, a[0])
		passFrom(t, g, 0)
		attackAt(t, g, 2, b[0])
		passFrom(t, g, 1)
		if paid {
			registerTimedTax(t, g, g.Seats[2].ID, "{1}")
			registerTimedTax(t, g, g.Seats[3].ID, "{1}")
			addMana(g.Seats[0], 1)
			attackAt(t, g, 2, a[0])
			if n := g.Seats[0].ManaPool.Total(); n != 0 {
				t.Fatalf("the first player has %d mana left, want the tax paid", n)
			}
		} else {
			passFrom(t, g, 0)
			registerTimedTax(t, g, g.Seats[2].ID, "{1}")
			registerTimedTax(t, g, g.Seats[3].ID, "{1}")
		}
		wantDecides(t, g, "the teammate's costs", 1, 1)
		passFrom(t, g, 1) // declines
		if c := findCard(g, b[0]); c.AttackingTarget != uuid.Nil || c.Tapped {
			t.Fatalf("the declined creature is attacking=%v tapped=%v", c.AttackingTarget, c.Tapped)
		}
		if paid {
			wantDecides(t, g, "back to the chooser for the teammate", 1, 2)
		} else {
			wantDecides(t, g, "back to the chooser for both", 0, 2)
			passFrom(t, g, 0)
			wantDecides(t, g, "and on to the teammate", 1, 2)
		}
		if err := g.DeclareAttacker(b[0], g.Seats[2].ID); !errors.Is(err, ErrAttackDeclined) {
			t.Fatalf("choosing it again: %v, want ErrAttackDeclined", err)
		}
		attackAt(t, g, 2, b[1])
		passFrom(t, g, 1)
		if !paid {
			addMana(g.Seats[0], 1)
			attackAt(t, g, 2, a[0])
		}
		wantDecides(t, g, "the teammate again", 1, 1)
		addMana(g.Seats[1], 1)
		attackAt(t, g, 3, b[1])
		wantAnnounced(t, g, "in the end", a[0], b[1])
		wantDecides(t, g, "after the attack", 0, 0)
	}
}

// Requirements bind the chooser at each player's part.
func TestTeamChosenAttackObeysEachPlayersRequirements(t *testing.T) {
	g, _, b := chosenTeamAttack(t, 2, 1, 1, func(g *Game, _, b []uuid.UUID) { goad(t, g, b[0], g.Seats[2].ID) })
	passFrom(t, g, 0)
	requirementErr(t, g.PassPriority())
	wantDecides(t, g, "after the refused finish", 1, 2)
	attackAt(t, g, 3, b[0])
	passFrom(t, g, 1)
	wantDecides(t, g, "the teammate's targets", 1, 1)
}

// "Can't attack alone": the teammate's creature is company; when the
// chooser gives it none, it is taken out before anyone picks targets.
func TestTeamChosenAttackCantAttackAlone(t *testing.T) {
	g, a, b := chosenTeamAttack(t, 2, 1, 1, func(g *Game, a, _ []uuid.UUID) {
		limitOnlyFor(t, g, a[0], AttackLimit{Scope: AttackLimitNotAlone, Max: 1})
	})
	attackAt(t, g, 2, a[0])
	passFrom(t, g, 0)
	wantDecides(t, g, "the teammate's attackers", 1, 2)
	attackAt(t, g, 2, b[0])
	passFrom(t, g, 1)
	passFrom(t, g, 0)
	passFrom(t, g, 1)
	wantAnnounced(t, g, "with company", a[0], b[0])

	g, a, _ = chosenTeamAttack(t, 2, 1, 1, func(g *Game, a, _ []uuid.UUID) {
		limitOnlyFor(t, g, a[0], AttackLimit{Scope: AttackLimitNotAlone, Max: 1})
	})
	attackAt(t, g, 2, a[0])
	passFrom(t, g, 0)
	passFrom(t, g, 1)
	wantAnnounced(t, g, "alone")
	wantDecides(t, g, "after it was taken out", 0, 0)
	if c := findCard(g, a[0]); c.AttackingTarget != uuid.Nil {
		t.Error("it still attacks alone")
	}
}

// Mid-declaration is a restore point and an undo point: the second
// player's half is still theirs to finish.
func TestTeamChosenAttackRoundTrip(t *testing.T) {
	g, a, b := chosenTeamAttack(t, 2, 1, 1, nil)
	attackAt(t, g, 2, a[0])
	passFrom(t, g, 0)
	attackAt(t, g, 2, b[0])
	passFrom(t, g, 1)
	passFrom(t, g, 0)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	back, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	for name, h := range map[string]*Game{"restored": back, "cloned": g.Clone()} {
		if !reflect.DeepEqual(h.AttackHandoff, g.AttackHandoff) {
			t.Fatalf("%s handoff %+v, want %+v", name, h.AttackHandoff, g.AttackHandoff)
		}
		wantDecides(t, h, name, 1, 1)
		passFrom(t, h, 1)
		wantAnnounced(t, h, name, a[0], b[0])
	}
}

// A chooser who leaves takes their team, and the game ends; the table is
// not left waiting for them.
func TestTeamChosenAttackChooserLeaves(t *testing.T) {
	for _, seat := range []int{2, 0} {
		g, _, _ := chosenTeamAttack(t, seat, 1, 1, nil)
		passFrom(t, g, 0)
		if err := g.Concede(g.Seats[seat].ID); err != nil {
			t.Fatal(err)
		}
		if g.State != StateEnded {
			t.Errorf("seat %d left mid-choice and the game is %v", seat, g.State)
		}
	}
}

// "End turn" doesn't make the chooser's choice, for either teammate.
func TestEndTurnWaitsForAChosenTeamAttack(t *testing.T) {
	g, _, b := chosenTeamAttack(t, 0, 1, 1, nil)
	if err := g.EndTurnByPassingFor(g.Seats[0].ID); err != nil {
		t.Fatal(err)
	}
	g.SettlePassTurn()
	wantDecides(t, g, "after the chooser ends their own part", 1, 0)
	attackAt(t, g, 2, b[0])
	g.SettlePassTurn()
	wantDecides(t, g, "until they finish the teammate's", 1, 0)
}

// The blocking half: the chooser declares both defending teammates'
// blocks, or the other defender's when they are one of them.
func TestTeamChosenBlocksCoverBothDefenders(t *testing.T) {
	for _, declarer := range []int{0, 1, 2, 3} {
		g, atk, walls := teamBlockTableWith(t, func(g *Game, _, _ []uuid.UUID) {
			g.BeginDeclarationControlForEffect(DeclarationControl{Declarer: g.Seats[declarer].ID, SourceName: warcraftName, Blockers: true})
		}, 2, 3)
		for _, s := range []int{2, 3} {
			if got := controllerOfSeat(g, s); got != declarer {
				t.Fatalf("declarer %d: seat %d's blocks are made by seat %d", declarer, s, got)
			}
		}
		// Each wall blocks the attacker at the other defender.
		for i, s := range []int{2, 3} {
			if err := g.DeclareBlocker(walls[i], atk[1-i]); err != nil {
				t.Fatalf("declarer %d: seat %d's block: %v", declarer, s, err)
			}
			if err := g.FinishBlocks(g.Seats[s].ID); err != nil {
				t.Fatal(err)
			}
			if got := controllerOfSeat(g, s); got != s {
				t.Errorf("declarer %d: seat %d is still decided by seat %d", declarer, s, got)
			}
		}
		if g.Turn.PriorityHolder != 0 {
			t.Errorf("declarer %d: priority with seat %d after the blocks", declarer, g.Turn.PriorityHolder)
		}
	}
}
