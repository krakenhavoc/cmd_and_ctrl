package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// team_turns_test.go: shared team turns (CR 805, ADR 0248 §7), one test
// per cited rule of the pinned CR (2026-09-25).

func passTurnT(t *testing.T, g *Game) {
	t.Helper()
	if err := g.PassTurn(); err != nil {
		t.Fatalf("PassTurn: %v", err)
	}
}

// CR 805.4, 805.2: teams take turns, on the primary player's seat; the
// teammate's turn begins with it ("until your next turn" counts both).
func TestTeamsTakeTurns(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("first turn on seat %d, want 0", g.Turn.ActiveSeat)
	}
	var seats []int
	for range 4 {
		passTurnT(t, g)
		seats = append(seats, g.Turn.ActiveSeat)
	}
	if want := []int{2, 0, 2, 0}; !equalInts(seats, want) {
		t.Errorf("active seats %v, want %v", seats, want)
	}
	// Team 1 has had turns 1, 3 and 5; team 2 turns 2 and 4.
	for i, p := range g.Seats {
		if want := []int{3, 3, 2, 2}[i]; p.TurnsBegun != want {
			t.Errorf("seat %d has begun %d turns, want %d (its team's)", i, p.TurnsBegun, want)
		}
	}
	g.WithWriteLock(func() {
		if !g.IsActiveTeamPlayerLocked(g.Seats[1].ID) || g.IsActiveTeamPlayerLocked(g.Seats[2].ID) {
			t.Error("on team 1's turn seat 1 should be active and seat 2 not")
		}
	})
}

// CR 103.8b, 810.6: the team that plays first skips its first draw.
// CR 805.4b: each player on a team draws in that team's draw step.
func TestTeamDrawStep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	hands := func() []int {
		out := make([]int, 4)
		for i, p := range g.Seats {
			out[i] = p.Hand.Size()
		}
		return out
	}
	before := hands()
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	if got := hands(); !equalInts(got, before) {
		t.Errorf("team 1's first draw step drew: %v → %v", before, got)
	}
	advanceToStepOfSeat(t, g, 2, StepPrecombatMain)
	got := hands()
	want := []int{before[0], before[1], before[2] + 1, before[3] + 1}
	if !equalInts(got, want) {
		t.Errorf("team 2's draw step: %v, want %v (each player draws)", got, want)
	}
}

// CR 805.4a with 307.1: either player of the active team may cast a
// sorcery in their team's main phase; the other team may not.
func TestTeammateHasSorceryTiming(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	g.WithWriteLock(func() {
		if !g.SorcerySpeedOpenLocked(g.Seats[1].ID) {
			t.Error("the active seat's teammate has no sorcery timing")
		}
		if g.SorcerySpeedOpenLocked(g.Seats[2].ID) {
			t.Error("a nonactive team's player has sorcery timing")
		}
	})
}

// CR 805.4 with 502.3: in the team's untap step each teammate's
// permanents untap.
func TestTeammatesPermanentsUntap(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var mine, theirs uuid.UUID
	g.WithWriteLock(func() {
		mine = pushReadyAttackerForTest(g, g.Seats[1].ID, "Team 1 Bear", 2)
		theirs = pushReadyAttackerForTest(g, g.Seats[3].ID, "Team 2 Bear", 2)
		findBattlefieldCard(g, mine).Tapped = true
		findBattlefieldCard(g, theirs).Tapped = true
	})
	passTurnT(t, g) // team 2's turn: seat 3's bear untaps, seat 1's does not.
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	if findBattlefieldCard(g, theirs).Tapped {
		t.Error("the nonprimary player's permanent did not untap in their team's untap step")
	}
	if !findBattlefieldCard(g, mine).Tapped {
		t.Error("the other team's permanent untapped")
	}
}

// CR 805.10a: a team attacks the other team; a teammate is not a legal
// target. CR 805.10b: the teammate's creatures join the attack.
func TestTeamAttacksTheOtherTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var bear uuid.UUID
	g.WithWriteLock(func() {
		bear = pushReadyAttackerForTest(g, g.Seats[1].ID, "Teammate Bear", 2)
		targets := g.AttackTargetsForEffect(g.Seats[1].ID)
		for _, tr := range targets {
			if tr.ID == g.Seats[0].ID {
				t.Error("a teammate is offered as an attack target")
			}
		}
		if err := g.canAttackTargetLocked(g.Seats[1].ID, g.Seats[0].ID); !errors.Is(err, ErrIllegalAttackTarget) {
			t.Errorf("attacking a teammate = %v, want ErrIllegalAttackTarget", err)
		}
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if _, err := g.DeclareAttackers([]AttackDeclaration{{Attacker: bear, Target: g.Seats[3].ID}}); err != nil {
		t.Fatalf("the active seat's teammate declaring an attacker: %v", err)
	}
	if c := findBattlefieldCard(g, bear); c.AttackingTarget != g.Seats[3].ID {
		t.Errorf("the teammate's bear attacks %v, want seat 3", c.AttackingTarget)
	}
}

// CR 805.10d: either defending player may block a creature attacking
// the other.
func TestEitherDefenderMayBlock(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var attacker, blocker uuid.UUID
	g.WithWriteLock(func() {
		attacker = pushReadyAttackerForTest(g, g.Seats[0].ID, "Attacker", 2)
		blocker = pushReadyAttackerForTest(g, g.Seats[3].ID, "Blocker", 2)
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if _, err := g.DeclareAttackers([]AttackDeclaration{{Attacker: attacker, Target: g.Seats[2].ID}}); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		a, b := findBattlefieldCard(g, attacker), findBattlefieldCard(g, blocker)
		if r := g.blockDefenderRefusalLocked(a, b); r.Reason != "" {
			t.Errorf("seat 3 blocking an attacker aimed at seat 2: %+v", r)
		}
		if !g.defendsAgainstLocked(a, g.Seats[3].ID) || g.defendsAgainstLocked(a, g.Seats[1].ID) {
			t.Error("defendsAgainstLocked should cover the defending team only")
		}
	})
}

// CR 805.3: the team that plays first takes its turn on its primary
// seat, even when its other player won the roll.
func TestTeamStartsOnItsPrimarySeat(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		if got := g.teamStartingSeatLocked(1); got != 0 {
			t.Errorf("seat 1's team starts on seat %d, want 0", got)
		}
		if got := g.teamStartingSeatLocked(3); got != 2 {
			t.Errorf("seat 3's team starts on seat %d, want 2", got)
		}
	})
}

// CR 103.8c and 103.8a are unchanged at a free-for-all table: a
// four-player table's starting player draws, a two-player one does not.
func TestFreeForAllFirstDrawUnchanged(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	before := g.Seats[0].Hand.Size()
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	if got := g.Seats[0].Hand.Size(); got != before+1 {
		t.Errorf("four-player starting seat hand %d → %d, want one draw", before, got)
	}
	var seats []int
	for range 4 {
		passTurnT(t, g)
		seats = append(seats, g.Turn.ActiveSeat)
	}
	if want := []int{1, 2, 3, 0}; !equalInts(seats, want) {
		t.Errorf("free-for-all rotation %v, want %v", seats, want)
	}
}

// CR 805.10b: the active team has one combined attack. The active seat's
// pass in declare attackers hands the declaration to its teammate, who
// may still add attackers; the teammate's pass ends it. Before #8618 the
// active seat's pass ended it, so once the active seat had attacked its
// teammate's creatures could not join.
func TestTeammateJoinsTheAttackAfterTheActiveSeatPasses(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var mine, mates uuid.UUID
	g.WithWriteLock(func() {
		mine = pushReadyAttackerForTest(g, g.Seats[0].ID, "Active Bear", 2)
		mates = pushReadyAttackerForTest(g, g.Seats[1].ID, "Teammate Bear", 3)
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if g.Turn.PriorityHolder != 0 {
		t.Fatalf("priority with seat %d in declare attackers, want 0", g.Turn.PriorityHolder)
	}
	if err := g.DeclareAttacker(mine, g.Seats[2].ID); err != nil {
		t.Fatalf("the active seat declaring: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the active seat's pass: %v", err)
	}
	if g.Turn.Step != StepDeclareAttackers || g.Turn.PriorityHolder != 1 {
		t.Fatalf("after the active seat's pass: %s with seat %d, want declare_attackers with seat 1", g.Turn.Step, g.Turn.PriorityHolder)
	}
	g.WithWriteLock(func() {
		if g.attackDeclarationOverLocked() {
			t.Error("the declaration is over before the teammate has declared")
		}
	})
	if err := g.DeclareAttacker(mates, g.Seats[3].ID); err != nil {
		t.Fatalf("the teammate joining the attack: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the teammate's pass: %v", err)
	}
	g.WithWriteLock(func() {
		if !g.attackDeclarationOverLocked() {
			t.Error("the declaration is still open after the teammate's pass")
		}
		if !g.announcedAttacks[mine] || !g.announcedAttacks[mates] {
			t.Errorf("announced: active %v, teammate %v; want both locked in by the teammate's pass", g.announcedAttacks[mine], g.announcedAttacks[mates])
		}
	})
	if c := findBattlefieldCard(g, mates); c.AttackingTarget != g.Seats[3].ID {
		t.Errorf("the teammate's bear attacks %v, want seat 3", c.AttackingTarget)
	}
}

// The other order: the active seat declines, its teammate attacks alone.
// And a free-for-all table still ends the declaration on the active
// player's pass.
func TestTeamAttackDeclarationPasses(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var mates uuid.UUID
	g.WithWriteLock(func() {
		mates = pushReadyAttackerForTest(g, g.Seats[1].ID, "Teammate Bear", 3)
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if err := g.DeclareAttacker(mates, g.Seats[2].ID); err != nil {
		t.Fatalf("the teammate attacking after the active seat declined: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if !g.attackDeclarationOverLocked() || !g.announcedAttacks[mates] {
			t.Error("the teammate's pass did not end and lock in the declaration")
		}
		if g.attackDeclarationHandsToTeammateLocked() {
			t.Error("a closed declaration still hands on")
		}
	})

	ffa := newActiveGame(t)
	var bear uuid.UUID
	ffa.WithWriteLock(func() {
		bear = pushReadyAttackerForTest(ffa, ffa.Seats[0].ID, "Bear", 2)
	})
	advanceToStepOfSeat(t, ffa, 0, StepDeclareAttackers)
	if err := ffa.DeclareAttacker(bear, ffa.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	if err := ffa.PassPriority(); err != nil {
		t.Fatal(err)
	}
	ffa.WithWriteLock(func() {
		if !ffa.attackDeclarationOverLocked() {
			t.Error("a free-for-all declaration stays open after the active player's pass")
		}
	})
}
