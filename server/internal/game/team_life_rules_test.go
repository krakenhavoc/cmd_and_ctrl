package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_life_rules_test.go: the CR 810 rules ADR 0248 cites that
// team_test.go and team_turns_test.go did not yet pin, one test per
// rule, from the pinned CR (2026-09-25).

// teamLifeChange has player p gain or lose n life through the CR 614 window, as a
// resolving effect does, and runs the state checks (which sync the team).
func teamLifeChange(t *testing.T, g *Game, p *Player, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(uuid.New(), p.ID, n); err != nil {
			t.Fatalf("life change: %v", err)
		}
		g.runStateChecksLocked()
	})
}

// CR 810.9g: "If an effect says that a player can't gain life, no player
// on that player's team can gain life." Seat 0 can't gain life, so its
// teammate's gain does nothing either; the other team gains as usual.
func TestTeamCantGainLifeCoversTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		if !g.PlayerCantGainLifeForEffect(uuid.New(), g.Seats[0].ID, Duration{}, "Skullcrack") {
			t.Fatal("no record written")
		}
	})
	teamLifeChange(t, g, g.Seats[1], 5)
	teamLifeChange(t, g, g.Seats[2], 5)
	if got := lives(g); !slices.Equal(got, []int{30, 30, 35, 35}) {
		t.Errorf("after 5 gained by seats 1 and 2: %v, want [30 30 35 35]", got)
	}
}

// The same record at a free-for-all table covers only the player it
// names: the reader is unchanged without teams.
func TestCantGainLifeIsPerPlayerWithoutTeams(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	before := lives(g)
	g.WithWriteLock(func() {
		g.PlayerCantGainLifeForEffect(uuid.New(), g.Seats[0].ID, Duration{}, "Skullcrack")
	})
	teamLifeChange(t, g, g.Seats[1], 5)
	if got := g.Seats[1].Life; got != before[1]+5 {
		t.Errorf("seat 1 at %d, want %d: seat 0's record reached it", got, before[1]+5)
	}
}

// CR 102.3 with CR 810.9g: "your opponents can't gain life" (Atarka's
// Command) names the other team, not the caster's teammate.
func TestOpponentsCantGainLifeSparesTheTeammate(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		if !g.PlayersCantGainLifeForEffect(uuid.New(), g.Seats[0].ID, CantGainLifeOpponents, Duration{}, "Atarka's Command") {
			t.Fatal("no record written")
		}
	})
	teamLifeChange(t, g, g.Seats[1], 4)
	teamLifeChange(t, g, g.Seats[3], 4)
	if got := lives(g); !slices.Equal(got, []int{34, 34, 30, 30}) {
		t.Errorf("after 4 gained by seats 1 and 3: %v, want [34 34 30 30]", got)
	}
}

// CR 810.9h: "If an effect says that a player can't lose life, no player
// on that player's team can lose life or pay any amount of life other
// than 0." Seat 0 can't lose life (Courageous Resolve's fateful hour):
// damage to its teammate costs no life, and the teammate can pay 0 life
// but not 2.
func TestTeamCantLoseLifeCoversTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		g.GrantLifeLossLockForEffect(g.Seats[0].ID, "Courageous Resolve", uuid.New(), Duration{})
	})
	teamDamage(t, g, g.Seats[1], 6)
	teamLifeChange(t, g, g.Seats[1], -3)
	teamDamage(t, g, g.Seats[2], 6)
	if got := lives(g); !slices.Equal(got, []int{30, 30, 24, 24}) {
		t.Errorf("after 6 damage and 3 loss to seat 1 and 6 damage to seat 2: %v, want [30 30 24 24]", got)
	}
	g.WithWriteLock(func() {
		if g.CanPayLifeLocked(g.Seats[1], 2) {
			t.Error("the teammate of a player who can't lose life can pay 2 life")
		}
		if !g.CanPayLifeLocked(g.Seats[1], 0) {
			t.Error("the teammate can't pay 0 life (players can always pay 0)")
		}
		if !g.CanPayLifeLocked(g.Seats[2], 2) {
			t.Error("the other team can't pay life")
		}
	})
}

// CR 810.9h through the stored rule (ModCantLoseLife): a record for one
// player of a team covers the teammate.
func TestTeamCantLoseLifeRecordCoversTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		g.RegisterScopedRuleEffectForEffect(uuid.New(), ScopeGame, uuid.Nil,
			[]Mod{{Kind: ModCantLoseLife, Player: g.Seats[2].ID}}, g.UntilEndOfTurnDuration(), "can't lose life")
	})
	teamLifeChange(t, g, g.Seats[3], -5)
	if got := lives(g); !slices.Equal(got, []int{30, 30, 30, 30}) {
		t.Errorf("after 5 lost by seat 3: %v, want no change", got)
	}
}

// CR 810.9e: "A player can't exchange life totals with their teammate."
// A teammate's total is the team's (CR 810.9a), so the two are always
// equal and an exchange between them moves nothing, whatever the team
// has been dealt.
func TestTeammatesLifeTotalsAreAlwaysEqual(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teamDamage(t, g, g.Seats[0], 7)
	teamLifeChange(t, g, g.Seats[1], 2)
	if a, b := g.Seats[0].Life, g.Seats[1].Life; a != b || a != 25 {
		t.Fatalf("teammates at %d and %d, want 25 both", a, b)
	}
}

// CR 810.9d: "If an effect would set the life total of each player on a
// team to a number, that team chooses one of its members. On that team,
// only that player is affected." The engine sets each player in seat
// order (CR 119.5: each gains or loses the difference), and the team is
// synced after each change, so the second member already stands at the
// number and loses nothing. For one number for everyone (Repay in Kind,
// "each player's life total becomes 1"), that is the team's total at the
// number, whichever member the team chose.
func TestEachPlayersLifeBecomesSetsTheTeamOnce(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teamDamage(t, g, g.Seats[2], 17) // team 2 on 13
	for _, p := range g.Seats {
		teamLifeChange(t, g, p, 7-p.Life)
	}
	if got := lives(g); !slices.Equal(got, []int{7, 7, 7, 7}) {
		t.Errorf("each player's life total becomes 7: %v, want [7 7 7 7]", got)
	}
}

// CR 810.2: Two-Headed Giant uses the shared team turns option (CR 805):
// turning the option on is all it takes, and on the first turn both
// players of the starting team are active.
func TestTwoHeadedGiantUsesSharedTeamTurns(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		var active []int
		for i, p := range g.Seats {
			if g.IsActiveTeamPlayerLocked(p.ID) {
				active = append(active, i)
			}
		}
		if !slices.Equal(active, []int{0, 1}) {
			t.Errorf("active players %v, want seats 0 and 1", active)
		}
	})
}

// CR 810.8: the normal rules for winning and losing (CR 104), with the
// team additions. CR 104.2a: a player still in the game wins once all of
// their opponents have left it; a team that has lost leaves (CR 800.4a),
// so the team still in wins together.
func TestTwoHeadedGiantLastTeamStandingWins(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("winners %v, want the whole of team 1", got)
	}
	for i := 2; i < 4; i++ {
		if !g.Seats[i].Eliminated {
			t.Errorf("seat %d of the conceding team is still in", i)
		}
	}
}

// CR 810.11: larger teams (Three-Headed Giant and up) are a variant of
// the variant, with 15 more life and 5 more poison for each extra player.
// ADR 0248 §3 seats exactly four: a table holds MaxPlayers, so a fifth
// player is refused at a Two-Headed Giant table and no team ever has more
// than two, nor starts above 30.
func TestTwoHeadedGiantHasNoLargerTeams(t *testing.T) {
	if MaxPlayers != TwoHeadedGiantSeats {
		t.Fatalf("a table seats %d, a Two-Headed Giant game %d: CR 810.11's larger teams would need their own life and poison", MaxPlayers, TwoHeadedGiantSeats)
	}
	g := newTwoHeadedGiantLobby(t, 4)
	if _, err := g.AddPlayer("E", buildTestDeck("Commander 5")); err == nil {
		t.Fatal("a fifth player was seated at a Two-Headed Giant table")
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, tm := range g.Teams {
		if n := len(g.teamMembersLocked(tm.ID)); n != 2 || tm.Life != 30 {
			t.Errorf("team %d: %d players on %d life, want 2 on 30", tm.ID, n, tm.Life)
		}
	}
}

// #522, ADR 0248 §8: a snapshot taken in the middle of a shared team turn
// restores into the same turn: the active team, both active players and
// the team totals, and play goes on from there. The fields the team seam
// added are additive (omitted at a free-for-all table,
// TestFreeForAllSnapshotHasNoTeamFields) and read back as written.
func TestTeamTurnRestoresMidTurn(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	passTurnT(t, g) // team 2's turn: seats 2 and 3 active
	teamDamage(t, g, g.Seats[0], 4)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	again, err := json.Marshal(r.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	// The seam's fields are seats[].team, teams, settings.twoHeadedGiant
	// and the turn they are read with: each round-trips byte for byte.
	// (takenAt and the layer version are the capture's own and move.)
	var before, after map[string]json.RawMessage
	if err := json.Unmarshal(raw, &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(again, &after); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"seats", "teams", "settings", "turn"} {
		if before[k] == nil {
			t.Errorf("the snapshot has no %q", k)
		}
		if string(before[k]) != string(after[k]) {
			t.Errorf("%q differs after a restore", k)
		}
	}
	if r.Turn.ActiveSeat != 2 {
		t.Errorf("restored on seat %d's turn, want 2", r.Turn.ActiveSeat)
	}
	r.WithWriteLock(func() {
		if !r.IsActiveTeamPlayerLocked(r.Seats[3].ID) || r.IsActiveTeamPlayerLocked(r.Seats[1].ID) {
			t.Error("restored: seat 3 should be active and seat 1 not")
		}
	})
	if got := lives(r); !slices.Equal(got, []int{26, 26, 30, 30}) {
		t.Errorf("restored lives %v, want [26 26 30 30]", got)
	}
	// Play goes on: the next turn is team 1's, and the team still shares.
	passTurnT(t, r)
	if r.Turn.ActiveSeat != 0 {
		t.Errorf("after the restored turn, seat %d is active, want 0", r.Turn.ActiveSeat)
	}
	teamDamage(t, r, r.Seats[1], 6)
	if got := lives(r); !slices.Equal(got, []int{20, 20, 30, 30}) {
		t.Errorf("restored game after 6 to seat 1: %v, want [20 20 30 30]", got)
	}
}
