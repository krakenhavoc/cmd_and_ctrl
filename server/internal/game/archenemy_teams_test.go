package game

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

// archenemy_teams_test.go is ADR 0231 slice 2b (#10028): at an Archenemy
// table the archenemy's opponents are one team (owner answer Q4(b), CR
// 102.3), each player loses alone, and the game ends when the archenemy
// loses or when every team member has.

// fourSeatArchenemyGame is a started four-seat Archenemy game, seat 0 the
// archenemy, at the archenemy's first turn with every hand kept.
func fourSeatArchenemyGame(t *testing.T) (*Game, *Player) {
	t.Helper()
	resolved := 0
	return archenemyGameSeats(t, testSchemes(12), &resolved, 4)
}

// CR 102.3: the archenemy is team 1 alone, everyone else team 2, so a team
// member's only opponent is the archenemy.
func TestArchenemyTeamsAreSeatedAtStart(t *testing.T) {
	g, arch := fourSeatArchenemyGame(t)
	if !g.TeamsInPlay() || g.SharesTeamTurns() {
		t.Fatalf("teams in play %v, shared %v; want teams that share nothing", g.TeamsInPlay(), g.SharesTeamTurns())
	}
	if len(g.Teams) != 0 {
		t.Errorf("Game.Teams = %v, want no shared totals", g.Teams)
	}
	for _, p := range g.Seats {
		want := ArchenemyOpponentsTeamID
		if p == arch {
			want = ArchenemyTeamID
		}
		if p.Team != want {
			t.Errorf("seat %d team %d, want %d", p.Seat, p.Team, want)
		}
	}
	for _, a := range g.Seats {
		for _, b := range g.Seats {
			if a == b {
				continue
			}
			want := a == arch || b == arch
			if got := g.IsOpponent(a.ID, b.ID); got != want {
				t.Errorf("IsOpponent(seat %d, seat %d) = %v, want %v", a.Seat, b.Seat, got, want)
			}
		}
	}
	if arch.Life != ArchenemyStartingLife {
		t.Errorf("archenemy life %d, want %d", arch.Life, ArchenemyStartingLife)
	}
	if g.Seats[1].Life == arch.Life {
		t.Error("a team member started at the archenemy's life: the team shares no life total")
	}
}

// A team member may attack only the archenemy (CR 102.3); the archenemy
// may attack any of them.
func TestArchenemyTeamMembersCantAttackEachOther(t *testing.T) {
	g, arch := fourSeatArchenemyGame(t)
	targets := func(p *Player) []int {
		var out []int
		for _, tr := range g.AttackTargetsForEffect(p.ID) {
			if tr.Kind == AttackTargetPlayer {
				out = append(out, g.playerByIDLocked(tr.ID).Seat)
			}
		}
		slices.Sort(out)
		return out
	}
	if got := targets(arch); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("the archenemy may attack %v, want [1 2 3]", got)
	}
	for _, p := range g.Seats[1:] {
		if got := targets(p); !slices.Equal(got, []int{0}) {
			t.Errorf("seat %d may attack %v, want only the archenemy", p.Seat, got)
		}
	}
	if err := g.canAttackTargetLocked(g.Seats[1].ID, g.Seats[2].ID); !errors.Is(err, ErrIllegalAttackTarget) {
		t.Errorf("a team member attacking a teammate = %v, want ErrIllegalAttackTarget", err)
	}
}

// CR 701.15b with the team map: a creature the archenemy goaded must
// attack a player other than the archenemy if able, and it is not able,
// since its controller's teammates are not attackable. So it attacks the
// archenemy, and it may not stay home.
func TestArchenemyGoadedTeamMemberAttacksTheArchenemy(t *testing.T) {
	g, arch := fourSeatArchenemyGame(t)
	passTurnTo(t, g, 1)
	me := g.Seats[1]
	x := pushKeywordCreature(t, g, me, 2, 2)
	goad(t, g, x, arch.ID)
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(x, g.Seats[2].ID); err == nil {
		t.Fatal("a goaded creature attacked its controller's teammate")
	}
	requirementErr(t, g.PassPriority())
	if err := g.DeclareAttacker(x, arch.ID); err != nil {
		t.Fatalf("the goaded creature at the archenemy: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("pass with the goaded creature attacking the archenemy: %v", err)
	}
}

// The game ends when the archenemy loses, with two or three team members
// still in, and the whole team wins: one who had already lost included
// (CR 104.2c).
func TestArchenemyLossEndsTheGameAndTheTeamWins(t *testing.T) {
	g, arch := fourSeatArchenemyGame(t)
	if err := g.Concede(g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive {
		t.Fatalf("a team member's loss ended the game (%s)", g.State)
	}
	if g.Seats[1].Eliminated || g.Seats[2].Eliminated {
		t.Fatal("a team member's loss took a teammate out: an Archenemy team loses one player at a time")
	}
	if err := g.Concede(arch.ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateEnded || g.Outcome == nil || g.Outcome.Kind != OutcomeWin {
		t.Fatalf("state %s outcome %+v, want the game won", g.State, g.Outcome)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("winners %v, want the whole team [1 2 3]", got)
	}
}

// The archenemy wins once every team member has lost.
func TestArchenemyWinsWhenEveryTeamMemberHasLost(t *testing.T) {
	g, arch := fourSeatArchenemyGame(t)
	for _, seat := range []int{1, 2} {
		if err := g.Concede(g.Seats[seat].ID); err != nil {
			t.Fatal(err)
		}
		if g.State != StateActive {
			t.Fatalf("the game ended with seat %d out and a team member left (%s)", seat, g.State)
		}
	}
	if err := g.Concede(g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{arch.Seat}) {
		t.Errorf("winners %v, want the archenemy alone", got)
	}
}

// A snapshot carries the teams.
func TestArchenemyTeamsSurviveASnapshot(t *testing.T) {
	g, arch := fourSeatArchenemyGame(t)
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
	for i, p := range back.Seats {
		if p.Team != g.Seats[i].Team {
			t.Errorf("seat %d team %d after restore, want %d", i, p.Team, g.Seats[i].Team)
		}
	}
	if !back.IsOpponent(back.Seats[1].ID, arch.ID) || back.IsOpponent(back.Seats[1].ID, back.Seats[2].ID) {
		t.Error("the restored game lost the team map")
	}
}

// A card that says a team member wins makes that player the winner alone:
// no Archenemy rule makes it the team's, as CR 810.8a does for Two-Headed
// Giant.
func TestArchenemyTeamMembersCardWinIsTheirOwn(t *testing.T) {
	g, _ := fourSeatArchenemyGame(t)
	g.WithWriteLock(func() {
		if ended, err := g.WinTheGameForEffect(g.Seats[2].ID, g.Seats[2].ID); !ended || err != nil {
			t.Fatalf("ended %v, err %v", ended, err)
		}
	})
	if g.Outcome == nil || g.Outcome.Winner != g.Seats[2].ID {
		t.Fatalf("outcome %+v, want seat 2 alone", g.Outcome)
	}
}
