package game

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_block_declaration_test.go: the defending team's one combined block
// (CR 805.10d, ADR 0248 §7, #9085). Seats 0 and 1 attack, 2 and 3 defend.

// teamBlockTable stands in declare_blockers with one attacker for each
// target seat and a possible blocker for each defender.
func teamBlockTable(t *testing.T, targets ...int) (g *Game, attackers, walls []uuid.UUID) {
	t.Helper()
	return teamBlockTableWith(t, nil, targets...)
}

// teamBlockTableWith is teamBlockTable with `mod` run on the creatures
// before combat.
func teamBlockTableWith(t *testing.T, mod func(g *Game, attackers, walls []uuid.UUID), targets ...int) (g *Game, attackers, walls []uuid.UUID) {
	t.Helper()
	g = newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		for range targets {
			attackers = append(attackers, pushReadyAttackerForTest(g, g.Seats[0].ID, "Attacker", 2))
		}
		for _, seat := range []int{2, 3} {
			walls = append(walls, pushReadyAttackerForTest(g, g.Seats[seat].ID, "Wall", 2))
		}
		if mod != nil {
			mod(g, attackers, walls)
		}
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	for i, seat := range targets {
		if err := g.DeclareAttacker(attackers[i], g.Seats[seat].ID); err != nil {
			t.Fatal(err)
		}
	}
	advanceToStepOfSeat(t, g, 0, StepDeclareBlockers)
	return g, attackers, walls
}

// teamBlockLog is the seats and kinds of the block declaration's events.
func teamBlockLog(g *Game) []string {
	var out []string
	for _, ev := range g.Events {
		switch ev.Kind {
		case EventBlock, EventBecomesBlocked, EventBlockersDeclared, EventAttacksUnblocked:
			for _, s := range g.Seats {
				if s.ID == ev.Actor {
					out = append(out, s.Name+" "+string(ev.Kind))
				}
			}
		}
	}
	return out
}

func wantTeamBlockLog(t *testing.T, g *Game, want ...string) {
	t.Helper()
	if got := teamBlockLog(g); !slices.Equal(got, want) {
		t.Errorf("block events %q, want %q", got, want)
	}
}

func unblockedNow(g *Game, id uuid.UUID) (unblocked, blocked bool) {
	g.WithWriteLock(func() {
		unblocked, blocked = g.UnblockedAttackerForEffect(id), g.BlockedAttackerForEffect(id)
	})
	return
}

func finishTeamBlocks(t *testing.T, g *Game, seat int) {
	t.Helper()
	if err := g.FinishBlocks(g.Seats[seat].ID); err != nil {
		t.Fatalf("seat %d: %v", seat, err)
	}
}

func TestTeamsAttackerIsSettledByTheLastDeclaration(t *testing.T) {
	for _, order := range [][]int{{2, 3}, {3, 2}} {
		g, attackers, _ := teamBlockTable(t, 2)
		stepProbe(t, g, g.Seats[0].ID, EventAttacksUnblocked, "9085-unblocked", func(Event, *Card) bool { return true })
		finishTeamBlocks(t, g, order[0])
		if u, b := unblockedNow(g, attackers[0]); u || b {
			t.Errorf("order %v: with a teammate declaring the attacker reads unblocked %v, blocked %v", order, u, b)
		}
		wantTeamBlockLog(t, g)
		if n := g.Turn.PriorityHolder; n != NoPriority {
			t.Errorf("order %v: seat %d has priority before the team is done", order, n)
		}
		finishTeamBlocks(t, g, order[1])
		if u, _ := unblockedNow(g, attackers[0]); !u {
			t.Errorf("order %v: the attacker should read unblocked", order)
		}
		a, b := g.Seats[2].Name, g.Seats[3].Name
		wantTeamBlockLog(t, g, a+" blockers_declared", a+" attacks_unblocked", b+" blockers_declared")
		if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
			t.Errorf("order %v: seat %d has priority, want the active seat", order, g.Turn.PriorityHolder)
		}
	}
}

// Both players attacked: each block and each unblocked attacker is
// announced once, for the player it attacks, after every block.
func TestTeamsBlocksAreAnnouncedTogether(t *testing.T) {
	g, attackers, walls := teamBlockTable(t, 2, 3)
	stepProbe(t, g, g.Seats[0].ID, EventAttacksUnblocked, "9085-both", func(Event, *Card) bool { return true })
	// Seat 2 blocks the creature attacking its teammate.
	if err := g.DeclareBlocker(walls[0], attackers[1]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 2)
	wantTeamBlockLog(t, g)
	finishTeamBlocks(t, g, 3)
	a, b := g.Seats[2].Name, g.Seats[3].Name
	wantTeamBlockLog(t, g, a+" block", a+" becomes_blocked",
		a+" blockers_declared", a+" attacks_unblocked", b+" blockers_declared")
	if u, bl := unblockedNow(g, attackers[1]); u || !bl {
		t.Error("the creature attacking seat 3 is blocked by seat 2's creature")
	}
}

// The step ending with a teammate pending completes and announces both.
func TestStepEndingAnnouncesATeamsHeldBlocks(t *testing.T) {
	g, _, _ := teamBlockTable(t, 2)
	stepProbe(t, g, g.Seats[0].ID, EventAttacksUnblocked, "9085-step", func(Event, *Card) bool { return true })
	finishTeamBlocks(t, g, 2)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	a, b := g.Seats[2].Name, g.Seats[3].Name
	wantTeamBlockLog(t, g, a+" blockers_declared", a+" attacks_unblocked", b+" blockers_declared")
}

// A teammate who leaves while declaring takes the team, and the game, with
// them (CR 810.8a, 810.8b): nothing is announced.
func TestTeammateLeavingWhileDeclaringEndsTheGame(t *testing.T) {
	for name, leave := range map[string]func(g *Game){
		"concedes": func(g *Game) {
			if err := g.Concede(g.Seats[3].ID); err != nil {
				t.Fatal(err)
			}
		},
		"loses": func(g *Game) {
			g.WithWriteLock(func() {
				g.Seats[3].Life = 0
				g.runStateChecksLocked()
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, _, _ := teamBlockTable(t, 2)
			stepProbe(t, g, g.Seats[0].ID, EventAttacksUnblocked, "9085-leave", func(Event, *Card) bool { return true })
			finishTeamBlocks(t, g, 2)
			leave(g)
			if g.State != StateEnded {
				t.Fatalf("the game is %s, want ended", g.State)
			}
			wantTeamBlockLog(t, g)
		})
	}
}

// A restore point or an undo with one teammate done and the other pending
// still owes both announcements, once each.
func TestTeamsHeldBlocksRoundTrip(t *testing.T) {
	g, attackers, _ := teamBlockTable(t, 2)
	stepProbe(t, g, g.Seats[0].ID, EventAttacksUnblocked, "9085-restore", func(Event, *Card) bool { return true })
	finishTeamBlocks(t, g, 2)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	mid := g.Clone()
	finishTeamBlocks(t, g, 3)
	g.RestoreFrom(mid)
	for name, h := range map[string]*Game{"restored": restored, "undone": g} {
		if u, _ := unblockedNow(h, attackers[0]); u {
			t.Errorf("%s: the attacker reads unblocked with a teammate declaring", name)
		}
		finishTeamBlocks(t, h, 3)
		a, b := h.Seats[2].Name, h.Seats[3].Name
		wantTeamBlockLog(t, h, a+" blockers_declared", a+" attacks_unblocked", b+" blockers_declared")
	}
}

// A file written before #9085, with one teammate done, had already
// announced that player: only the other is announced after the restore.
func TestAnOlderFilesDeclaredTeammateIsNotAnnouncedAgain(t *testing.T) {
	g, attackers, _ := teamBlockTable(t, 2)
	stepProbe(t, g, g.Seats[0].ID, EventAttacksUnblocked, "9085-older", func(Event, *Card) bool { return true })
	snap := g.CaptureSnapshot()
	snap.BlocksDeclared = map[uuid.UUID]bool{g.Seats[2].ID: true}
	restored, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	if u, _ := unblockedNow(restored, attackers[0]); u {
		t.Error("the attacker reads unblocked with a teammate declaring")
	}
	finishTeamBlocks(t, restored, 3)
	wantTeamBlockLog(t, restored, restored.Seats[3].Name+" blockers_declared")
}

// The client's "needs N blockers" lasts while anyone on the team declares.
func TestMinBlockersLastsWhileATeammateDeclares(t *testing.T) {
	g, attackers, _ := teamBlockTable(t, 2)
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, attackers[0])
		c.Keywords = append(c.Keywords, "menace")
		g.recomputeLayersLocked()
	})
	minimum := func() (n int) {
		g.WithWriteLock(func() { n = g.MinBlockersForEffect(findBattlefieldCard(g, attackers[0])) })
		return
	}
	if n := minimum(); n != 2 {
		t.Fatalf("setup: minimum %d, want 2", n)
	}
	finishTeamBlocks(t, g, 2)
	if n := minimum(); n != 2 {
		t.Errorf("with the teammate declaring: minimum %d, want 2", n)
	}
	finishTeamBlocks(t, g, 3)
	if n := minimum(); n != 0 {
		t.Errorf("after the team's blocks: minimum %d, want 0", n)
	}
}
