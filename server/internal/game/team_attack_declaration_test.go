package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_attack_declaration_test.go: the active team's one combined attack
// (CR 805.10b, ADR 0248 §7, #9339). Seats 0 and 1 attack, 2 and 3 defend.

// teamAttackTable stands in declare_attackers with `mine` creatures for
// seat 0 and `mates` for seat 1. `mod` runs before combat.
func teamAttackTable(t *testing.T, mine, mates int, mod func(g *Game, mine, mates []uuid.UUID)) (g *Game, a, b []uuid.UUID) {
	t.Helper()
	g = newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		for range mine {
			a = append(a, pushReadyAttackerForTest(g, g.Seats[0].ID, "Mine", 2))
		}
		for range mates {
			b = append(b, pushReadyAttackerForTest(g, g.Seats[1].ID, "Mate's", 2))
		}
	})
	if mod != nil {
		mod(g, a, b)
	}
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	return g, a, b
}

func attackAt(t *testing.T, g *Game, seat int, ids ...uuid.UUID) {
	t.Helper()
	if _, err := g.DeclareAttackers(declsAt(g.Seats[seat].ID, ids...)); err != nil {
		t.Fatalf("declaring %d attackers at seat %d: %v", len(ids), seat, err)
	}
}

// limitOnlyFor puts `l` on one creature.
func limitOnlyFor(t *testing.T, g *Game, id uuid.UUID, l AttackLimit) {
	t.Helper()
	stubCombatLimits(t, []AttackLimit{l}, nil)
	g.WithWriteLock(func() {
		findBattlefieldCard(g, id).OracleID = combatLimitOracle
		g.recomputeLayersLocked()
	})
}

func passFrom(t *testing.T, g *Game, seat int) {
	t.Helper()
	if g.Turn.PriorityHolder != seat {
		t.Fatalf("priority with seat %d in %s, want seat %d", g.Turn.PriorityHolder, g.Turn.Step, seat)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("seat %d's pass: %v", seat, err)
	}
}

func announced(g *Game) []uuid.UUID {
	var out []uuid.UUID
	for _, ev := range attackEvents(g) {
		out = append(out, ev.CardID)
	}
	return out
}

func wantAnnounced(t *testing.T, g *Game, when string, want ...uuid.UUID) {
	t.Helper()
	got := announced(g)
	if len(got) != len(want) {
		t.Fatalf("%s: %d attacks announced, want %d", when, len(got), len(want))
	}
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Errorf("%s: attacker %s was not announced", when, id)
		}
	}
}

// Both players attack with one bulk declaration each. Nothing is announced
// until the second is done, then both go out in one batch and the active
// player has priority (CR 508.2).
func TestTeamAttacksWithOneBulkDeclarationEach(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		g, a, b := teamAttackTable(t, 2, 2, func(g *Game, _, _ []uuid.UUID) { g.TurnOrderReversed = reversed })
		attackAt(t, g, 2, a...)
		wantAnnounced(t, g, "after the first player attacks")
		passFrom(t, g, 0)
		if g.Turn.Step != StepDeclareAttackers || g.Turn.PriorityHolder != 1 {
			t.Fatalf("reversed %v: %s with seat %d, want declare_attackers with seat 1", reversed, g.Turn.Step, g.Turn.PriorityHolder)
		}
		attackAt(t, g, 3, b...)
		wantAnnounced(t, g, "after both attack", append(slices.Clone(a), b...)...)
		evs := attackEvents(g)
		for _, ev := range evs {
			if ev.Batch != evs[0].Batch {
				t.Errorf("reversed %v: the attack was announced in more than one batch", reversed)
			}
		}
		if _, err := g.DeclareAttackers(declsAt(g.Seats[2].ID, a[0])); !errors.Is(err, ErrAttackersAlreadyDeclared) {
			t.Errorf("reversed %v: declaring after the team is done = %v", reversed, err)
		}
	}
}

// The reversed order, every way round: nobody attacks, and the step ends.
func TestReversedTeamDeclaringNothingEndsTheStep(t *testing.T) {
	g, _, _ := teamAttackTable(t, 1, 1, func(g *Game, _, _ []uuid.UUID) { g.TurnOrderReversed = true })
	passFrom(t, g, 0)
	passFrom(t, g, 1)
	for range 4 {
		if g.Turn.Step != StepDeclareAttackers {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.Step == StepDeclareAttackers {
		t.Errorf("the step never ended; priority with seat %d", g.Turn.PriorityHolder)
	}
}

// Whoever attacks, and whichever way they declare it, the attack is
// announced once, by the teammate's pass at the latest.
func TestTeamAttackPassesAndDeclarations(t *testing.T) {
	bulk := func(g *Game, target, id uuid.UUID) error {
		_, err := g.DeclareAttackers(declsAt(target, id))
		return err
	}
	single := func(g *Game, target, id uuid.UUID) error { return g.DeclareAttacker(id, target) }
	for name, tc := range map[string]struct {
		first, second func(g *Game, target, id uuid.UUID) error
	}{
		"bulk, pass":     {bulk, nil},
		"single, pass":   {single, nil},
		"pass, bulk":     {nil, bulk},
		"pass, single":   {nil, single},
		"bulk, single":   {bulk, single},
		"single, bulk":   {single, bulk},
		"single, single": {single, single},
	} {
		t.Run(name, func(t *testing.T) {
			g, a, b := teamAttackTable(t, 1, 1, nil)
			var want []uuid.UUID
			if tc.first != nil {
				if err := tc.first(g, g.Seats[2].ID, a[0]); err != nil {
					t.Fatal(err)
				}
				want = append(want, a[0])
			}
			passFrom(t, g, 0)
			wantAnnounced(t, g, "after the active seat's pass")
			if tc.second != nil {
				if err := tc.second(g, g.Seats[3].ID, b[0]); err != nil {
					t.Fatal(err)
				}
				want = append(want, b[0])
			}
			if g.Turn.PriorityHolder == 1 {
				passFrom(t, g, 1)
			}
			wantAnnounced(t, g, "after the teammate is done", want...)
			g.WithWriteLock(func() {
				if !g.attackDeclarationOverLocked() {
					t.Error("the declaration is still open")
				}
			})
		})
	}
}

// Triggers of the combined attack go on the stack together and the active
// player has priority over them (CR 508.2, 508.2b).
func TestTeamAttackTriggersGoOnTheStackTogether(t *testing.T) {
	for _, bulk := range []bool{true, false} {
		g, a, b := teamAttackTable(t, 1, 1, nil)
		for _, seat := range []int{0, 1} {
			g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Banner", OracleID: "9339-banner",
				TypeLine: "Artifact", Owner: g.Seats[seat].ID, Controller: g.Seats[seat].ID})
		}
		prev := CatalogTriggers
		t.Cleanup(func() { CatalogTriggers = prev })
		CatalogTriggers = func(id string) []TriggeredAbility {
			if id != "9339-banner" {
				return prev(id)
			}
			return []TriggeredAbility{{
				Watches: []EventKind{EventAttack}, Key: "banner",
				AppliesTo: func(ev Event, src *Card, _ Characteristic, _ *Game) bool { return ev.Actor == src.Controller },
				Build: func(_ Event, src *Card, _ Characteristic, _ *Game) *StackItem {
					return &StackItem{ID: uuid.New(), Controller: src.Controller, SourceCardID: src.InstanceID, Kind: StackItemTriggered, Commutes: true}
				},
			}}
		}
		attackAt(t, g, 2, a...)
		if n := len(g.StackMeta) + len(g.PendingTriggers); n != 0 {
			t.Fatalf("%d triggers before the teammate has declared", n)
		}
		passFrom(t, g, 0)
		if bulk {
			attackAt(t, g, 2, b...)
		} else {
			if err := g.DeclareAttacker(b[0], g.Seats[2].ID); err != nil {
				t.Fatal(err)
			}
			passFrom(t, g, 1)
		}
		if n := len(g.StackMeta); n != 2 {
			t.Errorf("bulk %v: %d triggers on the stack, want both players'", bulk, n)
		}
		if g.Turn.PriorityHolder != 0 {
			t.Errorf("bulk %v: seat %d has priority over the triggers, want the active seat", bulk, g.Turn.PriorityHolder)
		}
	}
}

// Before passing, the first player may add an attacker or take one back;
// after it their half is done.
func TestFirstPlayerMayReviseUntilTheyPass(t *testing.T) {
	g, a, _ := teamAttackTable(t, 3, 1, nil)
	attackAt(t, g, 2, a[0])
	attackAt(t, g, 3, a[1])
	if err := g.UndeclareAttacker(g.Seats[0].ID, a[0]); err != nil {
		t.Fatalf("taking one back: %v", err)
	}
	if c := findBattlefieldCard(g, a[0]); c.Tapped || c.AttackingTarget != uuid.Nil {
		t.Error("the creature taken back is still tapped or attacking")
	}
	passFrom(t, g, 0)
	if err := g.DeclareAttacker(a[2], g.Seats[2].ID); !errors.Is(err, ErrAttackersAlreadyDeclared) {
		t.Errorf("adding one after passing = %v", err)
	}
	if _, err := g.DeclareAttackers(declsAt(g.Seats[2].ID, a[2])); !errors.Is(err, ErrAttackersAlreadyDeclared) {
		t.Errorf("adding one in bulk after passing = %v", err)
	}
	if err := g.UndeclareAttacker(g.Seats[0].ID, a[1]); !errors.Is(err, ErrAttackersAlreadyDeclared) {
		t.Errorf("taking one back after passing = %v", err)
	}
	passFrom(t, g, 1)
	wantAnnounced(t, g, "at the end", a[1])
}

// A teammate with nothing that can attack isn't waited for: the first
// player's bulk declaration is announced at once, as at any other table.
func TestATeammateWhoCannotAttackIsNotWaitedFor(t *testing.T) {
	g, a, b := teamAttackTable(t, 1, 1, nil)
	g.WithWriteLock(func() { findBattlefieldCard(g, b[0]).Tapped = true })
	attackAt(t, g, 2, a...)
	wantAnnounced(t, g, "at once", a...)
	if g.Turn.PriorityHolder != 0 {
		t.Errorf("priority with seat %d, want the active seat", g.Turn.PriorityHolder)
	}
}

// Acting while the declaration waits doesn't end it.
func TestAPriorityBoundaryDoesNotEndTheFirstHalf(t *testing.T) {
	g, a, b := teamAttackTable(t, 1, 1, nil)
	attackAt(t, g, 2, a...)
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	wantAnnounced(t, g, "after a boundary in the first half")
	passFrom(t, g, 0)
	// The teammate taps for mana, say, before choosing.
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	wantAnnounced(t, g, "after a boundary in the second half")
	attackAt(t, g, 2, b...)
	wantAnnounced(t, g, "when both are done", a[0], b[0])
}

// The step skipped with the first half staged announces it.
func TestStepEndingAnnouncesATeamsHeldAttack(t *testing.T) {
	g, a, _ := teamAttackTable(t, 1, 1, nil)
	attackAt(t, g, 2, a...)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	wantAnnounced(t, g, "after the step", a...)
}

// CR 508.1d: each player's own requirements are judged at their pass.
func TestTeammatesAttackRequirementsAreJudgedAtTheirPass(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mine := mustAttackCreature(t, g, g.Seats[0], 1)
	mates := mustAttackCreature(t, g, g.Seats[1], 1)
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if re := requirementErr(t, g.PassPriority()); re.Attacker != mine {
		t.Errorf("the active seat's refusal names %s, want its own creature", re.Attacker)
	}
	attackAt(t, g, 2, mine)
	passFrom(t, g, 0)
	if re := requirementErr(t, g.PassPriority()); re.Attacker != mates {
		t.Errorf("the teammate's refusal names %s, want its own creature", re.Attacker)
	}
	g.WithWriteLock(func() {
		if owed := g.MustAttackForEffect(); len(owed) != 1 || len(owed[mates]) == 0 {
			t.Errorf("owed attacks %v, want the teammate's creature", owed)
		}
	})
	attackAt(t, g, 2, mates)
	wantAnnounced(t, g, "at the end", mine, mates)
	g.WithWriteLock(func() {
		if !g.HadToAttackThisCombatForEffect(mine) || !g.HadToAttackThisCombatForEffect(mates) {
			t.Error("both creatures had to attack")
		}
	})
}

// CR 508.1c: a limit on the combat counts the whole team's attackers, so
// one player's attack under Silent Arbiter leaves the teammate none.
func TestAttackLimitCountsTheWholeTeam(t *testing.T) {
	stubCombatLimits(t, []AttackLimit{{Scope: AttackLimitEachCombat, Max: 1}}, nil)
	g := newTwoHeadedGiantGame(t)
	pushLimitSource(t, g, g.Seats[2], "Arbiter")
	mine := mustAttackCreature(t, g, g.Seats[0], 1)
	mates := mustAttackCreature(t, g, g.Seats[1], 1)
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	attackAt(t, g, 2, mine)
	wantAnnounced(t, g, "at once: the teammate has no attack left", mine)
	if err := g.DeclareAttacker(mates, g.Seats[2].ID); err == nil {
		t.Error("a second attacker was allowed")
	}
}

// CR 506.5: a creature that can't attack alone is judged over the team. A
// teammate's attacker is company; without one it is taken out.
func TestCantAttackAloneIsJudgedOverTheTeam(t *testing.T) {
	for _, joins := range []bool{true, false} {
		g, a, b := teamAttackTable(t, 1, 1, nil)
		limitOnlyFor(t, g, a[0], AttackLimit{Scope: AttackLimitNotAlone, Max: 1})
		attackAt(t, g, 2, a...)
		g.WithWriteLock(func() {
			if g.AttackAloneUnmetForEffect() != nil {
				t.Error("the first player's pass is withheld while a teammate can still join")
			}
		})
		passFrom(t, g, 0)
		if joins {
			attackAt(t, g, 3, b...)
			wantAnnounced(t, g, "with company", a[0], b[0])
			continue
		}
		passFrom(t, g, 1)
		wantAnnounced(t, g, "alone")
		if c := findBattlefieldCard(g, a[0]); c.AttackingTarget != uuid.Nil || c.Tapped {
			t.Error("the lone creature still attacks, or stayed tapped")
		}
	}
}

// The teammate's own creature that can't attack alone needs company of
// theirs, and they can still give it.
func TestTeammatesLoneCreatureOwesACompanion(t *testing.T) {
	g, _, b := teamAttackTable(t, 0, 2, nil)
	limitOnlyFor(t, g, b[0], AttackLimit{Scope: AttackLimitNotAlone, Max: 1})
	passFrom(t, g, 0)
	if err := g.DeclareAttacker(b[0], g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if err := g.PassPriority(); !errors.Is(err, ErrAttackLimit) {
		t.Fatalf("the pass with a lone creature = %v, want ErrAttackLimit", err)
	}
	if err := g.DeclareAttacker(b[1], g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	passFrom(t, g, 1)
	wantAnnounced(t, g, "together", b...)
}

// "You can't attack with an odd number of creatures" is each player's own.
func TestEvenHandCountsOnePlayersAttackers(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	withEvenHand(t, g, g.Seats[1])
	var a, b []uuid.UUID
	g.WithWriteLock(func() {
		a = append(a, pushReadyAttackerForTest(g, g.Seats[0].ID, "Mine", 2))
		for range 2 {
			b = append(b, pushReadyAttackerForTest(g, g.Seats[1].ID, "Mate's", 2))
		}
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	attackAt(t, g, 2, a...)
	passFrom(t, g, 0)
	if err := g.DeclareAttacker(b[0], g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if err := g.PassPriority(); !errors.Is(err, ErrAttackLimit) {
		t.Fatalf("the teammate's odd attack = %v, want ErrAttackLimit", err)
	}
	if err := g.DeclareAttacker(b[1], g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	passFrom(t, g, 1)
	wantAnnounced(t, g, "at the end", a[0], b[0], b[1])
}

// A restore point or an undo with one player done and the other still to
// declare resumes there, and the attack is announced once.
func TestTeamsHeldAttackRoundTrip(t *testing.T) {
	for _, passed := range []bool{false, true} {
		g, a, b := teamAttackTable(t, 1, 1, nil)
		attackAt(t, g, 2, a...)
		if passed {
			passFrom(t, g, 0)
		}
		_, restored := roundTrip(t, g)
		mid := g.Clone()
		if !passed {
			passFrom(t, g, 0)
		}
		attackAt(t, g, 3, b...)
		g.RestoreFrom(mid)
		for name, h := range map[string]*Game{"restored": restored, "undone": g} {
			wantAnnounced(t, h, name)
			if !passed {
				passFrom(t, h, 0)
			}
			attackAt(t, h, 3, b...)
			wantAnnounced(t, h, name+", both done", a[0], b[0])
		}
	}
}

// A player on either team leaving takes their team, and the game, with
// them (CR 810.8a): nothing is announced and nobody is waited for.
func TestLeavingWithTheAttackHalfDeclaredEndsTheGame(t *testing.T) {
	for leaver := range 4 {
		for _, passed := range []bool{false, true} {
			g, a, _ := teamAttackTable(t, 1, 1, nil)
			attackAt(t, g, 2, a...)
			if passed {
				passFrom(t, g, 0)
			}
			if err := g.Concede(g.Seats[leaver].ID); err != nil {
				t.Fatal(err)
			}
			if g.State != StateEnded {
				t.Errorf("seat %d left (passed %v): the game is %s, want ended", leaver, passed, g.State)
			}
			wantAnnounced(t, g, "after the game ended")
		}
	}
}

// After nobody attacks, something resolving gives the team another chance
// (as at any table), and it is one declaration again.
func TestTeamMayStillAttackAfterDecliningAndAResolution(t *testing.T) {
	g, a, b := teamAttackTable(t, 1, 1, nil)
	passFrom(t, g, 0)
	passFrom(t, g, 1)
	// The other team's instant resolves: priority is the active seat's.
	g.WithWriteLock(func() { g.grantPriorityLocked(0) })
	attackAt(t, g, 2, a...)
	wantAnnounced(t, g, "with the teammate still to declare")
	passFrom(t, g, 0)
	attackAt(t, g, 2, b...)
	wantAnnounced(t, g, "when both are done", a[0], b[0])
}

// An Emperor table takes turns one player at a time: a bulk declaration is
// announced at once.
func TestEmperorBulkAttackIsAnnouncedAtOnce(t *testing.T) {
	g := newEmperorGame(t)
	// The starting player is an emperor, who sits between their generals
	// and can attack no one (TestEmperorAttacksOnlyNextDoor). The next
	// seat is one of their generals, beside an opposing general it can
	// attack. (The test used the starting seat and skipped on every run.)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	var id uuid.UUID
	g.WithWriteLock(func() {
		id = pushReadyAttackerForTest(g, g.Seats[seat].ID, "Bear", 2)
		for i, p := range g.Seats {
			if i != seat {
				pushReadyAttackerForTest(g, p.ID, "Other Bear", 2)
			}
		}
	})
	advanceToStepOfSeat(t, g, seat, StepDeclareAttackers)
	var target uuid.UUID
	g.WithWriteLock(func() {
		for _, r := range g.AttackTargetsForAttackerForEffect(findBattlefieldCard(g, id)) {
			target = r.ID
		}
	})
	if target == uuid.Nil {
		t.Fatalf("seat %d has nobody in range to attack", seat)
	}
	if _, err := g.DeclareAttackers(declsAt(target, id)); err != nil {
		t.Fatal(err)
	}
	wantAnnounced(t, g, "at once", id)
}

// CR 506.5: "attacks alone" reads the team's whole attack.
func TestExaltedReadsTheTeamsWholeAttack(t *testing.T) {
	for _, joins := range []bool{false, true} {
		g, a, b := teamAttackTable(t, 1, 1, func(g *Game, mine, _ []uuid.UUID) {
			g.WithWriteLock(func() { findBattlefieldCard(g, mine[0]).Keywords = []string{KeywordExalted} })
		})
		attackAt(t, g, 2, a...)
		passFrom(t, g, 0)
		if joins {
			attackAt(t, g, 2, b...)
		} else {
			passFrom(t, g, 1)
		}
		if got := len(g.StackMeta); got != 1 && !joins || got != 0 && joins {
			t.Errorf("teammate joins %v: %d exalted triggers", joins, got)
		}
	}
}

// Each combat of the turn is a new combined attack.
func TestTeamAttacksInAnAdditionalCombat(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	addPhases(t, g, AnchorThisMainPhase, PhaseKindCombat)
	var a, b []uuid.UUID
	g.WithWriteLock(func() {
		for range 2 {
			a = append(a, pushReadyAttackerForTest(g, g.Seats[0].ID, "Mine", 1))
			b = append(b, pushReadyAttackerForTest(g, g.Seats[1].ID, "Mate's", 1))
		}
	})
	for i := range 2 {
		advanceIntoStep(t, g, StepDeclareAttackers)
		attackAt(t, g, 2, a[i])
		wantAnnounced(t, g, "half-way", append(slices.Clone(a[:i]), b[:i]...)...)
		passFrom(t, g, 0)
		attackAt(t, g, 3, b[i])
		wantAnnounced(t, g, "both", append(slices.Clone(a[:i+1]), b[:i+1]...)...)
		advanceIntoStep(t, g, StepEndCombat)
	}
}

// The first player's enlist and band wait with their attack, and are paid
// and kept when it is announced.
func TestHeldAttackKeepsItsEnlistAndBand(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	enlister := enlisterForTest(g, g.Seats[0].ID)
	var helper, x, y, mate uuid.UUID
	g.WithWriteLock(func() {
		helper = pushReadyAttackerForTest(g, g.Seats[0].ID, "Helper", 3)
		x = pushReadyAttackerForTest(g, g.Seats[0].ID, "Bander", 1)
		y = pushReadyAttackerForTest(g, g.Seats[0].ID, "Banded", 1)
		findBattlefieldCard(g, x).Keywords = []string{"banding"}
		mate = pushReadyAttackerForTest(g, g.Seats[1].ID, "Mate's", 2)
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	at := g.Seats[2].ID
	if _, err := g.DeclareAttackers([]AttackDeclaration{
		{Attacker: enlister, Target: at, Enlist: helper},
		{Attacker: x, Target: at, Band: 1}, {Attacker: y, Target: at, Band: 1},
	}); err != nil {
		t.Fatal(err)
	}
	if n := len(enlistEvents(g)); n != 0 || findBattlefieldCard(g, helper).Tapped {
		t.Errorf("%d enlists paid before the teammate has declared", n)
	}
	passFrom(t, g, 0)
	attackAt(t, g, 2, mate)
	wantAnnounced(t, g, "both", enlister, x, y, mate)
	if n := len(enlistEvents(g)); n != 1 || !findBattlefieldCard(g, helper).Tapped {
		t.Errorf("%d enlists paid, want one, with the creature tapped", n)
	}
	g.WithWriteLock(func() {
		if m := g.bandMatesLocked(x); len(m) != 1 || m[0] != y {
			t.Errorf("the band is %v, want the other creature", m)
		}
	})
}

// wantRound has every seat pass in turn order from the active seat, all of
// them in declare_attackers, and the last pass end the step.
func wantRound(t *testing.T, g *Game, end Step) {
	t.Helper()
	seats := []int{0, 1, 2, 3}
	if g.TurnOrderReversed {
		seats = []int{0, 3, 2, 1}
	}
	for _, seat := range seats {
		if g.Turn.Step != StepDeclareAttackers {
			t.Fatalf("in %s before seat %d has passed", g.Turn.Step, seat)
		}
		passFrom(t, g, seat)
	}
	if g.Turn.Step != end {
		t.Errorf("after everyone passed: %s, want %s", g.Turn.Step, end)
	}
}

// CR 508.2 (#9438): once the team's attack is declared the active seat gets
// priority, and everyone passes over it once, however it was declared.
func TestActiveSeatGetsPriorityOverTheTeamsAttack(t *testing.T) {
	single := func(t *testing.T, g *Game, ids ...uuid.UUID) {
		for _, id := range ids {
			if err := g.DeclareAttacker(id, g.Seats[2].ID); err != nil {
				t.Fatal(err)
			}
		}
		passFrom(t, g, 1)
	}
	for name, tc := range map[string]struct {
		first  bool
		second func(t *testing.T, g *Game, ids ...uuid.UUID)
	}{
		"both, bulk":              {true, func(t *testing.T, g *Game, ids ...uuid.UUID) { attackAt(t, g, 2, ids...) }},
		"both, one at a time":     {true, single},
		"the first alone":         {true, func(t *testing.T, g *Game, _ ...uuid.UUID) { passFrom(t, g, 1) }},
		"the teammate, bulk":      {false, func(t *testing.T, g *Game, ids ...uuid.UUID) { attackAt(t, g, 2, ids...) }},
		"the teammate, by single": {false, single},
	} {
		for _, reversed := range []bool{false, true} {
			for _, restore := range []bool{false, true} {
				t.Run(name, func(t *testing.T) {
					g, a, b := teamAttackTable(t, 1, 2, func(g *Game, _, _ []uuid.UUID) { g.TurnOrderReversed = reversed })
					if tc.first {
						attackAt(t, g, 2, a...)
					}
					passFrom(t, g, 0)
					if restore {
						_, g = roundTrip(t, g)
					}
					mid := g.Clone()
					tc.second(t, g, b...)
					wantRound(t, g, StepDeclareBlockers)
					g.RestoreFrom(mid)
					tc.second(t, g, b...)
					wantRound(t, g, StepDeclareBlockers)
				})
			}
		}
	}
}

// Neither player attacks: the active seat has already passed on this board
// (CR 117.4), so the step ends on one pass from each player.
func TestTeamDeclaringNothingPassesOnce(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		g, _, _ := teamAttackTable(t, 1, 1, func(g *Game, _, _ []uuid.UUID) { g.TurnOrderReversed = reversed })
		passFrom(t, g, 0)
		passFrom(t, g, 1)
		for range 2 {
			if g.Turn.Step != StepDeclareAttackers || g.Turn.PriorityHolder < 2 {
				t.Fatalf("reversed %v: %s with seat %d, want an opponent's pass", reversed, g.Turn.Step, g.Turn.PriorityHolder)
			}
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		if g.Turn.Step != StepEndCombat {
			t.Errorf("reversed %v: %s, want end_combat", reversed, g.Turn.Step)
		}
	}
}

// The attack announced at a boundary while the teammate has priority (an
// opponent's life corrected, say) still waits for the active seat's pass.
func TestAttackAnnouncedAtABoundaryStillAsksTheActiveSeat(t *testing.T) {
	g, a, b := teamAttackTable(t, 1, 1, nil)
	attackAt(t, g, 2, a...)
	passFrom(t, g, 0)
	if err := g.DeclareAttacker(b[0], g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	wantAnnounced(t, g, "at the boundary", a[0], b[0])
	for _, seat := range []int{1, 2, 3, 0} {
		passFrom(t, g, seat)
	}
	if g.Turn.Step != StepDeclareBlockers {
		t.Errorf("%s, want declare_blockers", g.Turn.Step)
	}
}

// End turn stands for the first player's pass over the attack too, and the
// teammate's leaves the first player theirs.
func TestEndTurnPassesOverTheTeamsAttack(t *testing.T) {
	for who, holder := range []int{1, 0} {
		g, a, b := teamAttackTable(t, 1, 1, nil)
		attackAt(t, g, 2, a...)
		if who == 1 {
			if err := g.EndTurnByPassingFor(g.Seats[1].ID); err != nil {
				t.Fatal(err)
			}
			passFrom(t, g, 0)
		} else {
			if err := g.EndTurnByPassingFor(g.Seats[0].ID); err != nil {
				t.Fatal(err)
			}
			attackAt(t, g, 2, b...)
			g.SettlePassTurn()
		}
		if g.SettlePassTurn(); g.Turn.PriorityHolder != holder {
			t.Errorf("seat %d ended the turn: priority with seat %d, want %d", who, g.Turn.PriorityHolder, holder)
		}
	}
}
